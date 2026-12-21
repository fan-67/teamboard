package httpapi

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/go-chi/chi/v5"

	"teamboard/internal/auth"
	"teamboard/internal/store"
)

var allowedAttachmentExts = map[string]string{
	".md":   "text/markdown; charset=utf-8",
	".txt":  "text/plain; charset=utf-8",
	".pdf":  "application/pdf",
	".png":  "image/png",
	".jpg":  "image/jpeg",
	".jpeg": "image/jpeg",
	".gif":  "image/gif",
	".webp": "image/webp",
	".docx": "application/vnd.openxmlformats-officedocument.wordprocessingml.document",
	".xlsx": "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet",
	".csv":  "text/csv; charset=utf-8",
	".pptx": "application/vnd.openxmlformats-officedocument.presentationml.presentation",
	".zip":  "application/zip",
}

var inlineAttachmentExts = map[string]bool{
	".png":  true,
	".jpg":  true,
	".jpeg": true,
	".gif":  true,
	".webp": true,
	".pdf":  true,
	".txt":  true,
	".md":   true,
}

func (s *Server) uploadDir() string {
	if d := strings.TrimSpace(s.Cfg.UploadDir); d != "" {
		return d
	}
	return "./uploads"
}

func (s *Server) maxUploadMB() int {
	mb := s.Cfg.MaxUploadMB
	if mb <= 0 {
		return 20
	}
	if mb > 100 {
		return 100
	}
	return mb
}

func parseAttachmentTarget(targetTypeRaw, targetIDRaw string) (string, int64, string, bool) {
	targetType := strings.TrimSpace(targetTypeRaw)
	if targetType != "task" && targetType != "flow" {
		return "", 0, "target_type 必须为 task 或 flow", false
	}
	targetID, err := strconv.ParseInt(strings.TrimSpace(targetIDRaw), 10, 64)
	if err != nil || targetID <= 0 {
		return "", 0, "无效的 target_id", false
	}
	return targetType, targetID, "", true
}

func resolveAttachmentPath(uploadDir, storedName string) (string, error) {
	if storedName == "" || strings.ContainsAny(storedName, `/\`) || filepath.Base(storedName) != storedName || storedName == "." || storedName == ".." {
		return "", fmt.Errorf("invalid stored attachment name")
	}
	absDir, err := filepath.Abs(uploadDir)
	if err != nil {
		return "", err
	}
	absPath, err := filepath.Abs(filepath.Join(absDir, storedName))
	if err != nil {
		return "", err
	}
	rel, err := filepath.Rel(absDir, absPath)
	if err != nil || rel == "." || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return "", fmt.Errorf("attachment path escapes upload dir")
	}
	return absPath, nil
}

func resolveExistingAttachmentPath(uploadDir, storedName string) (string, error) {
	absPath, err := resolveAttachmentPath(uploadDir, storedName)
	if err != nil {
		return "", err
	}
	info, err := os.Stat(absPath)
	if err != nil {
		return "", err
	}
	if !info.Mode().IsRegular() {
		return "", fmt.Errorf("attachment is not a regular file")
	}
	return absPath, nil
}

func generateStoredAttachmentName(ext string) (string, error) {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", err
	}
	return hex.EncodeToString(b[:]) + strings.ToLower(ext), nil
}

func sanitizeHeaderFilename(name string) string {
	clean := strings.NewReplacer(`"`, "_", `\`, "_", "\r", "", "\n", "").Replace(name)
	if clean == "" {
		return "attachment"
	}
	return clean
}

func (s *Server) handleListAttachments(w http.ResponseWriter, r *http.Request) {
	targetType, targetID, msg, ok := parseAttachmentTarget(
		r.URL.Query().Get("target_type"),
		r.URL.Query().Get("target_id"),
	)
	if !ok {
		writeError(w, http.StatusUnprocessableEntity, msg)
		return
	}
	items, err := s.Store.ListAttachments(r.Context(), targetType, targetID)
	if err != nil {
		writeError(w, http.StatusServiceUnavailable, "附件列表加载失败")
		return
	}
	if items == nil {
		items = []store.Attachment{}
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"items":         items,
		"total":         len(items),
		"max_upload_mb": s.maxUploadMB(),
	})
}

func (s *Server) handleUploadAttachment(w http.ResponseWriter, r *http.Request) {
	maxMB := s.maxUploadMB()
	maxBytes := int64(maxMB) << 20
	r.Body = http.MaxBytesReader(w, r.Body, maxBytes+(1<<20))

	if err := r.ParseMultipartForm(8 << 20); err != nil {
		var maxErr *http.MaxBytesError
		if errors.As(err, &maxErr) {
			writeError(w, http.StatusRequestEntityTooLarge, fmt.Sprintf("上传文件超过最大限制 (%d MB)", maxMB))
			return
		}
		writeError(w, http.StatusUnprocessableEntity, "无效的上传表单")
		return
	}
	defer func() {
		if r.MultipartForm != nil {
			_ = r.MultipartForm.RemoveAll()
		}
	}()

	targetType, targetID, msg, ok := parseAttachmentTarget(
		r.FormValue("target_type"),
		r.FormValue("target_id"),
	)
	if !ok {
		writeError(w, http.StatusUnprocessableEntity, msg)
		return
	}

	switch targetType {
	case "task":
		if _, err := s.Store.GetTask(r.Context(), targetID); err != nil {
			if errors.Is(err, store.ErrNotFound) {
				writeError(w, http.StatusNotFound, "任务不存在")
				return
			}
			writeError(w, http.StatusServiceUnavailable, "校验任务失败")
			return
		}
	case "flow":
		if _, err := s.Store.GetFlowDetail(r.Context(), targetID); err != nil {
			if errors.Is(err, store.ErrNotFound) {
				writeError(w, http.StatusNotFound, "流程不存在")
				return
			}
			writeError(w, http.StatusServiceUnavailable, "校验流程失败")
			return
		}
	}

	file, header, err := r.FormFile("file")
	if err != nil {
		writeError(w, http.StatusUnprocessableEntity, "请选择要上传的文件")
		return
	}
	defer file.Close()

	normalized := strings.ReplaceAll(header.Filename, "\\", "/")
	filename := filepath.Base(normalized)
	if filename == "" || filename == "." || filename == ".." {
		writeError(w, http.StatusUnprocessableEntity, "无效的文件名")
		return
	}
	ext := strings.ToLower(filepath.Ext(filename))
	mimeType, allowed := allowedAttachmentExts[ext]
	if !allowed {
		writeError(w, http.StatusUnprocessableEntity, "不支持的文件扩展名")
		return
	}
	if header.Size > maxBytes {
		writeError(w, http.StatusRequestEntityTooLarge, fmt.Sprintf("上传文件超过最大限制 (%d MB)", maxMB))
		return
	}

	storedName, err := generateStoredAttachmentName(ext)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "生成文件名失败")
		return
	}

	uploadDir := s.uploadDir()
	if err := os.MkdirAll(uploadDir, 0o755); err != nil {
		writeError(w, http.StatusServiceUnavailable, "创建上传目录失败")
		return
	}
	destPath, err := resolveAttachmentPath(uploadDir, storedName)
	if err != nil {
		writeError(w, http.StatusBadRequest, "无效的存储路径")
		return
	}

	out, err := os.OpenFile(destPath, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o644)
	if err != nil {
		writeError(w, http.StatusServiceUnavailable, "保存文件失败")
		return
	}
	written, copyErr := io.Copy(out, io.LimitReader(file, maxBytes+1))
	closeErr := out.Close()
	if copyErr != nil || closeErr != nil {
		_ = os.Remove(destPath)
		writeError(w, http.StatusServiceUnavailable, "写入上传文件失败")
		return
	}
	if written > maxBytes {
		_ = os.Remove(destPath)
		writeError(w, http.StatusRequestEntityTooLarge, fmt.Sprintf("上传文件超过最大限制 (%d MB)", maxMB))
		return
	}

	cur := auth.CurrentUser(r.Context())
	created, err := s.Store.CreateAttachment(r.Context(), &store.Attachment{
		TargetType:   targetType,
		TargetID:     targetID,
		Filename:     filename,
		StoredName:   storedName,
		MimeType:     mimeType,
		SizeBytes:    written,
		UploaderID:   &cur.ID,
		UploaderName: cur.Name,
	})
	if err != nil {
		_ = os.Remove(destPath)
		writeError(w, http.StatusServiceUnavailable, "保存附件记录失败")
		return
	}

	s.audit(r, "attachment_upload", targetType, strconv.FormatInt(targetID, 10),
		fmt.Sprintf("attachment=%d filename=%s size=%d", created.ID, created.Filename, created.SizeBytes))
	writeJSON(w, http.StatusCreated, map[string]any{"attachment": created})
}

func (s *Server) handleDownloadAttachment(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil || id < 1 {
		writeError(w, http.StatusNotFound, "附件不存在")
		return
	}
	att, err := s.Store.GetAttachment(r.Context(), id)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			writeError(w, http.StatusNotFound, "附件不存在")
			return
		}
		writeError(w, http.StatusServiceUnavailable, "加载附件失败")
		return
	}

	fullPath, err := resolveExistingAttachmentPath(s.uploadDir(), att.StoredName)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			writeError(w, http.StatusNotFound, "附件文件不存在")
			return
		}
		writeError(w, http.StatusBadRequest, "无效的附件路径")
		return
	}

	ext := strings.ToLower(filepath.Ext(att.Filename))
	mimeType := strings.TrimSpace(att.MimeType)
	if mimeType == "" {
		if mapped, ok := allowedAttachmentExts[ext]; ok {
			mimeType = mapped
		} else {
			mimeType = "application/octet-stream"
		}
	}

	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Content-Type", mimeType)
	if r.URL.Query().Get("inline") == "1" && inlineAttachmentExts[ext] {
		w.Header().Set("Content-Disposition", "inline")
	} else {
		w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="%s"`, sanitizeHeaderFilename(att.Filename)))
	}
	http.ServeFile(w, r, fullPath)
}

func (s *Server) handleEditAttachmentContent(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil || id < 1 {
		writeError(w, http.StatusNotFound, "附件不存在")
		return
	}
	att, err := s.Store.GetAttachment(r.Context(), id)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			writeError(w, http.StatusNotFound, "附件不存在")
			return
		}
		writeError(w, http.StatusServiceUnavailable, "加载附件失败")
		return
	}

	ext := strings.ToLower(filepath.Ext(att.Filename))
	if ext != ".md" && ext != ".txt" {
		writeError(w, http.StatusBadRequest, "仅支持在线编辑 .md 或 .txt 附件")
		return
	}

	const maxEditBytes = 1 << 20
	r.Body = http.MaxBytesReader(w, r.Body, maxEditBytes)
	defer r.Body.Close()

	var req struct {
		Content *string `json:"content"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		var maxErr *http.MaxBytesError
		if errors.As(err, &maxErr) {
			writeError(w, http.StatusRequestEntityTooLarge, "编辑内容不能超过 1 MB")
			return
		}
		writeError(w, http.StatusUnprocessableEntity, "请求体格式错误")
		return
	}
	if req.Content == nil {
		writeError(w, http.StatusUnprocessableEntity, "缺少 content 字段")
		return
	}
	content := *req.Content
	if len(content) > maxEditBytes {
		writeError(w, http.StatusRequestEntityTooLarge, "编辑内容不能超过 1 MB")
		return
	}
	if !utf8.ValidString(content) {
		writeError(w, http.StatusUnprocessableEntity, "内容必须为有效的 UTF-8 文本")
		return
	}

	fullPath, err := resolveExistingAttachmentPath(s.uploadDir(), att.StoredName)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			writeError(w, http.StatusNotFound, "附件文件不存在")
			return
		}
		writeError(w, http.StatusBadRequest, "无效的附件路径")
		return
	}

	tmpFile, err := os.CreateTemp(filepath.Dir(fullPath), ".att-edit-*")
	if err != nil {
		writeError(w, http.StatusServiceUnavailable, "创建临时文件失败")
		return
	}
	tmpPath := tmpFile.Name()
	cleanupTmp := true
	defer func() {
		if cleanupTmp {
			_ = os.Remove(tmpPath)
		}
	}()

	data := []byte(content)
	if _, err := tmpFile.Write(data); err != nil {
		_ = tmpFile.Close()
		writeError(w, http.StatusServiceUnavailable, "写入附件内容失败")
		return
	}
	if err := tmpFile.Close(); err != nil {
		writeError(w, http.StatusServiceUnavailable, "保存附件内容失败")
		return
	}
	if err := os.Rename(tmpPath, fullPath); err != nil {
		writeError(w, http.StatusServiceUnavailable, "替换附件文件失败")
		return
	}
	cleanupTmp = false

	if err := s.Store.UpdateAttachmentSize(r.Context(), att.ID, int64(len(data))); err != nil {
		writeError(w, http.StatusServiceUnavailable, "更新附件大小失败")
		return
	}
	updated, err := s.Store.GetAttachment(r.Context(), att.ID)
	if err != nil {
		writeError(w, http.StatusServiceUnavailable, "加载更新后附件失败")
		return
	}

	s.audit(r, "attachment_edit", att.TargetType, strconv.FormatInt(att.TargetID, 10),
		fmt.Sprintf("attachment=%d filename=%s size=%d", updated.ID, updated.Filename, updated.SizeBytes))
	writeJSON(w, http.StatusOK, map[string]any{"attachment": updated})
}

func (s *Server) handleDeleteAttachment(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil || id < 1 {
		writeError(w, http.StatusNotFound, "附件不存在")
		return
	}
	att, err := s.Store.GetAttachment(r.Context(), id)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			writeError(w, http.StatusNotFound, "附件不存在")
			return
		}
		writeError(w, http.StatusServiceUnavailable, "加载附件失败")
		return
	}

	cur := auth.CurrentUser(r.Context())
	isUploader := att.UploaderID != nil && *att.UploaderID == cur.ID
	if !isUploader && !cur.IsAdmin {
		writeError(w, http.StatusForbidden, "仅上传者或系统管理员可删除该附件")
		return
	}

	if err := s.Store.DeleteAttachment(r.Context(), id); err != nil {
		if errors.Is(err, store.ErrNotFound) {
			writeError(w, http.StatusNotFound, "附件不存在")
			return
		}
		writeError(w, http.StatusServiceUnavailable, "删除附件记录失败")
		return
	}

	if fullPath, pathErr := resolveAttachmentPath(s.uploadDir(), att.StoredName); pathErr == nil {
		_ = os.Remove(fullPath)
	}

	s.audit(r, "attachment_delete", att.TargetType, strconv.FormatInt(att.TargetID, 10),
		fmt.Sprintf("attachment=%d filename=%s", att.ID, att.Filename))
	writeJSON(w, http.StatusOK, map[string]any{"status": "success", "id": id})
}
