-- 011_rag_docs.sql RAG 向量知识库：管理员可增删改，智能客服向量检索
CREATE TABLE IF NOT EXISTS rag_docs (
  id BIGINT AUTO_INCREMENT PRIMARY KEY,
  question VARCHAR(512) NOT NULL COMMENT '标准问法/知识标题（用于向量化）',
  answer TEXT NOT NULL COMMENT '回答内容',
  keywords VARCHAR(256) NOT NULL DEFAULT '' COMMENT '关键词兜底',
  embedding TEXT NOT NULL COMMENT '256维向量 JSON',
  enabled TINYINT NOT NULL DEFAULT 1 COMMENT '1启用 0停用',
  created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
  updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='RAG向量知识库条目';

-- 从旧 kb_entries 迁移种子知识（向量为空，首次检索时即时计算）
INSERT INTO rag_docs(question, answer, keywords, embedding)
SELECT CONCAT(category, ' ', keywords), answer, keywords, '[]' FROM kb_entries
WHERE NOT EXISTS (SELECT 1 FROM rag_docs r WHERE r.question COLLATE utf8mb4_unicode_ci = CONCAT(kb_entries.category, ' ', kb_entries.keywords) COLLATE utf8mb4_unicode_ci);
