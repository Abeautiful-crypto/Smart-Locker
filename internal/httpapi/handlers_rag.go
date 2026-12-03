package httpapi

import (
	"encoding/json"
	"net/http"
	"time"

	"smart-locker/internal/biz"
	"smart-locker/internal/store"
)

// 后台 RAG 知识库管理：超管/客服可查看，超管可增删改
func (s *Server) ragAuth(w http.ResponseWriter, r *http.Request) bool {
	claims, err := s.authStaff(r)
	if err != nil {
		writeErr(w, 401, err.Error())
		return false
	}
	if err := s.requireRole(claims, "super", "service"); err != nil {
		writeErr(w, 403, err.Error())
		return false
	}
	return true
}

func ragJSON(d *store.RAGDoc) map[string]any {
	return map[string]any{
		"id": d.ID, "question": d.Question, "answer": d.Answer,
		"keywords": d.Keywords, "enabled": d.Enabled,
		"createdAt": d.CreatedAt.Format("2006-01-02 15:04"), "updatedAt": d.UpdatedAt.Format("2006-01-02 15:04"),
	}
}

func (s *Server) handleAdminRAGList(w http.ResponseWriter, r *http.Request) {
	if !s.ragAuth(w, r) {
		return
	}
	list, err := s.st.ListRAG(r.Context())
	if err != nil {
		writeErr(w, 500, "查询知识库失败")
		return
	}
	// 列表不返回向量，避免响应过大
	out := []map[string]any{}
	for _, d := range list {
		out = append(out, ragJSON(d))
	}
	writeJSON(w, 200, map[string]any{"docs": out, "dim": 256})
}

type ragReq struct {
	Question string `json:"question"`
	Answer   string `json:"answer"`
	Keywords string `json:"keywords"`
	Enabled  *bool  `json:"enabled"`
}

func (s *Server) handleAdminRAGCreate(w http.ResponseWriter, r *http.Request) {
	if !s.ragAuth(w, r) {
		return
	}
	var req ragReq
	if err := readJSON(r, &req); err != nil || req.Question == "" || req.Answer == "" {
		writeErr(w, 400, "问题与答案不能为空")
		return
	}
	vec, _ := json.Marshal(biz.VectorOf(req.Question + " " + req.Keywords))
	d := &store.RAGDoc{Question: req.Question, Answer: req.Answer, Keywords: req.Keywords, Embedding: string(vec), Enabled: true, CreatedAt: time.Now(), UpdatedAt: time.Now()}
	if err := s.st.CreateRAG(r.Context(), d); err != nil {
		writeErr(w, 500, "创建失败")
		return
	}
	writeJSON(w, 200, ragJSON(d))
}

func (s *Server) handleAdminRAGUpdate(w http.ResponseWriter, r *http.Request) {
	if !s.ragAuth(w, r) {
		return
	}
	id, err := pathID(r, "id")
	if err != nil {
		writeErr(w, 400, "参数错误")
		return
	}
	var req ragReq
	if err := readJSON(r, &req); err != nil || req.Question == "" || req.Answer == "" {
		writeErr(w, 400, "问题与答案不能为空")
		return
	}
	vec, _ := json.Marshal(biz.VectorOf(req.Question + " " + req.Keywords))
	enabled := true
	if req.Enabled != nil {
		enabled = *req.Enabled
	}
	d := &store.RAGDoc{ID: id, Question: req.Question, Answer: req.Answer, Keywords: req.Keywords, Embedding: string(vec), Enabled: enabled, UpdatedAt: time.Now()}
	if err := s.st.UpdateRAG(r.Context(), d); err != nil {
		writeErr(w, 500, "更新失败")
		return
	}
	writeJSON(w, 200, ragJSON(d))
}

func (s *Server) handleAdminRAGDelete(w http.ResponseWriter, r *http.Request) {
	if !s.ragAuth(w, r) {
		return
	}
	id, err := pathID(r, "id")
	if err != nil {
		writeErr(w, 400, "参数错误")
		return
	}
	if err := s.st.DeleteRAG(r.Context(), id); err != nil {
		writeErr(w, 500, "删除失败")
		return
	}
	writeJSON(w, 200, map[string]bool{"ok": true})
}
