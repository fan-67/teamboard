package httpapi

import (
	"errors"
	"fmt"
	"net/http"
	"net/url"

	"github.com/go-chi/chi/v5"

	"teamboard/internal/backup"
)

func (s *Server) backupManager() *backup.Manager {
	if s.Backup != nil {
		return s.Backup
	}
	return &backup.Manager{
		Store:         s.Store,
		Dir:           s.Cfg.BackupDir,
		Enabled:       s.Cfg.BackupEnabled,
		IntervalHours: s.Cfg.BackupIntervalHours,
		RetainDays:    s.Cfg.BackupRetainDays,
	}
}

func (s *Server) handleListBackups(w http.ResponseWriter, _ *http.Request) {
	mgr := s.backupManager()
	items, err := mgr.List()
	if err != nil {
		writeError(w, http.StatusServiceUnavailable, "备份列表加载失败")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"supported":      mgr.Supported(),
		"driver":         s.Store.Driver(),
		"enabled":        mgr.Enabled,
		"interval_hours": mgr.IntervalHours,
		"retain_days":    mgr.RetainDays,
		"dir":            mgr.Dir,
		"items":          items,
	})
}

func (s *Server) handleCreateBackup(w http.ResponseWriter, r *http.Request) {
	mgr := s.backupManager()
	info, err := mgr.RunNow(r.Context())
	if err != nil {
		if errors.Is(err, backup.ErrUnsupported) {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
		writeError(w, http.StatusServiceUnavailable, "创建备份失败: "+err.Error())
		return
	}
	s.audit(r, "backup.create", "backup", info.Name, fmt.Sprintf("size=%d", info.Size))
	writeJSON(w, http.StatusCreated, info)
}

func backupParamName(r *http.Request) string {
	name := chi.URLParam(r, "name")
	if unescaped, err := url.PathUnescape(name); err == nil {
		return unescaped
	}
	return name
}

func (s *Server) handleDownloadBackup(w http.ResponseWriter, r *http.Request) {
	mgr := s.backupManager()
	name := backupParamName(r)
	fullPath, err := mgr.ResolvePath(name)
	if err != nil {
		switch {
		case errors.Is(err, backup.ErrInvalidName):
			writeError(w, http.StatusBadRequest, err.Error())
		case errors.Is(err, backup.ErrNotFound):
			writeError(w, http.StatusNotFound, err.Error())
		default:
			writeError(w, http.StatusServiceUnavailable, "读取备份失败")
		}
		return
	}
	w.Header().Set("Content-Type", "application/octet-stream")
	w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="%s"`, name))
	http.ServeFile(w, r, fullPath)
}

func (s *Server) handleDeleteBackup(w http.ResponseWriter, r *http.Request) {
	mgr := s.backupManager()
	name := backupParamName(r)
	if err := mgr.Delete(name); err != nil {
		switch {
		case errors.Is(err, backup.ErrInvalidName):
			writeError(w, http.StatusBadRequest, err.Error())
		case errors.Is(err, backup.ErrNotFound):
			writeError(w, http.StatusNotFound, err.Error())
		default:
			writeError(w, http.StatusServiceUnavailable, "删除备份失败")
		}
		return
	}
	s.audit(r, "backup.delete", "backup", name, "")
	writeJSON(w, http.StatusOK, map[string]any{
		"status": "success",
		"name":   name,
	})
}
