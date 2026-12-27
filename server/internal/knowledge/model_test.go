package knowledge

import (
	"bytes"
	"encoding/json"
	"os"
	"reflect"
	"testing"
	"time"
)

// SearchResponse 表示知识搜索接口的测试响应结构。
type SearchResponse struct {
	TraceID string `json:"trace_id"`
	Data    struct {
		Items []struct {
			KnowledgeID  string   `json:"knowledge_id"`
			Title        string   `json:"title"`
			Type         string   `json:"type"`
			Summary      string   `json:"summary"`
			GameVersions []string `json:"game_versions"`
			Revision     int      `json:"revision"`
		} `json:"items"`
		Total    int `json:"total"`
		Page     int `json:"page"`
		PageSize int `json:"page_size"`
	} `json:"data"`
}

// DetailResponse 表示知识详情接口的测试响应结构。
type DetailResponse struct {
	TraceID string `json:"trace_id"`
	Data    struct {
		KnowledgeID  string          `json:"knowledge_id"`
		Title        string          `json:"title"`
		Type         string          `json:"type"`
		Summary      string          `json:"summary"`
		Content      json.RawMessage `json:"content"`
		Source       KnowledgeSource `json:"source"`
		GameVersions []string        `json:"game_versions"`
		Revision     int             `json:"revision"`
		Status       KnowledgeStatus `json:"status"`
		UpdatedAt    time.Time       `json:"updated_at"`
	} `json:"data"`
}

func TestLoadKnowledgeSample(t *testing.T) {
	// 读取原始知识测试数据。
	rawData, err := os.ReadFile("../../testdata/knowledge/knowledge.json")
	if err != nil {
		t.Fatalf("读取测试知识数据失败: %v", err)
	}

	var item KnowledgeItem
	if err := json.Unmarshal(rawData, &item); err != nil {
		t.Fatalf("解析测试知识数据失败: %v", err)
	}

	// 检查知识基本字段。
	if item.KnowledgeID != "k001" {
		t.Errorf("knowledge_id 不正确: got %q, want %q", item.KnowledgeID, "k001")
	}
	if item.Title == "" {
		t.Error("title 不应为空")
	}
	if item.Summary == "" {
		t.Error("summary 不应为空")
	}
	if item.Type != KnowledgeTypeHero {
		t.Errorf("type 不正确: got %q", item.Type)
	}
	if item.Revision != 1 {
		t.Errorf("revision 不正确: got %d", item.Revision)
	}
	if len(item.GameVersions) != 1 || item.GameVersions[0] != "TEST_VERSION" {
		t.Errorf("game_versions 不正确: got %v", item.GameVersions)
	}
	if item.Status != KnowledgeStatusDraft {
		t.Errorf("status 不正确: got %q", item.Status)
	}
	if item.UpdatedAt.IsZero() {
		t.Error("updated_at 不应为空")
	}
	if item.Source.Name == "" {
		t.Error("source.name 不应为空")
	}

	// 检查正文必须是有效的非 null JSON 对象。
	if !json.Valid(item.Content) {
		t.Fatal("content 不是有效的 JSON")
	}
	var content map[string]json.RawMessage
	if err := json.Unmarshal(item.Content, &content); err != nil || content == nil {
		t.Fatal("content 必须是有效的 JSON 对象，不能为 null")
	}

	// 读取搜索响应样例。
	searchData, err := os.ReadFile("../../../docs/api/examples/knowledge-search.json")
	if err != nil {
		t.Fatalf("读取搜索响应样例失败: %v", err)
	}

	var search SearchResponse
	if err := json.Unmarshal(searchData, &search); err != nil {
		t.Fatalf("解析搜索响应样例失败: %v", err)
	}
	if search.TraceID == "" {
		t.Error("搜索响应 trace_id 不应为空")
	}
	if search.Data.Total != 1 || len(search.Data.Items) != 1 {
		t.Fatalf("搜索响应应包含一条知识: total=%d, items=%d",
			search.Data.Total, len(search.Data.Items))
	}

	searchItem := search.Data.Items[0]
	if searchItem.KnowledgeID != item.KnowledgeID {
		t.Errorf("搜索样例 knowledge_id 与原始数据不一致: got %q, want %q",
			searchItem.KnowledgeID, item.KnowledgeID)
	}
	if searchItem.Title != item.Title {
		t.Errorf("搜索样例 title 与原始数据不一致")
	}
	if searchItem.Type != string(item.Type) {
		t.Errorf("搜索样例 type 与原始数据不一致")
	}
	if searchItem.Summary != item.Summary {
		t.Errorf("搜索样例 summary 与原始数据不一致")
	}
	if !reflect.DeepEqual(searchItem.GameVersions, item.GameVersions) {
		t.Errorf("搜索样例 game_versions 与原始数据不一致")
	}
	if searchItem.Revision != item.Revision {
		t.Errorf("搜索样例 revision 与原始数据不一致")
	}

	// 读取详情响应样例。
	detailData, err := os.ReadFile("../../../docs/api/examples/knowledge-detail.json")
	if err != nil {
		t.Fatalf("读取详情响应样例失败: %v", err)
	}

	var detail DetailResponse
	if err := json.Unmarshal(detailData, &detail); err != nil {
		t.Fatalf("解析详情响应样例失败: %v", err)
	}
	if detail.TraceID == "" {
		t.Error("详情响应 trace_id 不应为空")
	}

	// 检查详情数据与原始知识数据一致。
	if detail.Data.KnowledgeID != item.KnowledgeID {
		t.Errorf("详情样例 knowledge_id 与原始数据不一致")
	}
	if detail.Data.Title != item.Title {
		t.Errorf("详情样例 title 与原始数据不一致")
	}
	if detail.Data.Type != string(item.Type) {
		t.Errorf("详情样例 type 与原始数据不一致")
	}
	if detail.Data.Summary != item.Summary {
		t.Errorf("详情样例 summary 与原始数据不一致")
	}
	if !reflect.DeepEqual(detail.Data.GameVersions, item.GameVersions) {
		t.Errorf("详情样例 game_versions 与原始数据不一致")
	}
	if detail.Data.Revision != item.Revision {
		t.Errorf("详情样例 revision 与原始数据不一致")
	}
	if detail.Data.Status != item.Status {
		t.Errorf("详情样例 status 与原始数据不一致")
	}
	if !detail.Data.UpdatedAt.Equal(item.UpdatedAt) {
		t.Errorf("详情样例 updated_at 与原始数据不一致")
	}
	if detail.Data.Source != item.Source {
		t.Errorf("详情样例 source 与原始数据不一致")
	}

	// 使用 JSON 语义比较正文，避免仅比较字节格式。
	if !json.Valid(detail.Data.Content) {
		t.Fatal("详情样例 content 不是有效 JSON")
	}
	var detailContentObject map[string]json.RawMessage
	if err := json.Unmarshal(detail.Data.Content, &detailContentObject); err != nil ||
		detailContentObject == nil {
		t.Fatal("详情样例 content 必须是有效的 JSON 对象，不能为 null")
	}
	if !bytes.Equal(
		bytes.TrimSpace(item.Content),
		bytes.TrimSpace(detail.Data.Content),
	) {
		var originalContent, detailContent any
		_ = json.Unmarshal(item.Content, &originalContent)
		_ = json.Unmarshal(detail.Data.Content, &detailContent)
		if !reflect.DeepEqual(originalContent, detailContent) {
			t.Error("详情样例 content 与原始数据不一致")
		}
	}
}
