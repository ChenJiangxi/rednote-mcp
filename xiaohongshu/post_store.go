package xiaohongshu

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/sirupsen/logrus"
)

// ============ 热度追踪数据存储模块 ============

// PostStats 帖子单次统计快照
type PostStats struct {
	NoteID       string    `json:"note_id"`
	RecordedAt   time.Time `json:"recorded_at"`
	LikedCount   int       `json:"liked_count"`
	CollectCount int       `json:"collect_count"`
	CommentCount int       `json:"comment_count"`
	ShareCount   int       `json:"share_count"`
}

// PostAnalytics 帖子分析结果
type PostAnalytics struct {
	NoteID          string       `json:"note_id"`
	Title           string       `json:"title"`
	CurrentStats    PostStats    `json:"current_stats"`
	History         []PostStats  `json:"history"`
	StatsSummary    StatsSummary `json:"stats_summary"`
	TrendAnalysis   string       `json:"trend_analysis"`
}

// StatsSummary 统计摘要
type StatsSummary struct {
	TotalPosts        int     `json:"total_posts"`
	AvgLikedCount     float64 `json:"avg_liked_count"`
	AvgCollectCount   float64 `json:"avg_collect_count"`
	AvgCommentCount   float64 `json:"avg_comment_count"`
	TopPostByLikes   string  `json:"top_post_by_likes"`
	TopPostByCollect string  `json:"top_post_by_collect"`
}

// PostStore 帖子数据存储
type PostStore struct {
	dataDir string
}

// NewPostStore 创建帖子存储实例
func NewPostStore(dataDir string) *PostStore {
	if dataDir == "" {
		dataDir = "data"
	}
	// 确保目录存在
	if err := os.MkdirAll(dataDir, 0755); err != nil {
		logrus.Warnf("Failed to create data directory: %v", err)
	}
	return &PostStore{dataDir: dataDir}
}

// getUserFilePath 获取用户数据文件路径
func (s *PostStore) getUserFilePath(userID string) string {
	return filepath.Join(s.dataDir, userID+"_posts.json")
}

// SavePostStats 保存帖子统计快照
func (s *PostStore) SavePostStats(userID string, stats PostStats) error {
	filePath := s.getUserFilePath(userID)

	var posts []PostStats

	// 读取现有数据
	if data, err := os.ReadFile(filePath); err == nil {
		if err := json.Unmarshal(data, &posts); err != nil {
			logrus.Warnf("Failed to parse existing posts data: %v", err)
		}
	}

	// 更新或添加新统计
	updated := false
	for i, post := range posts {
		if post.NoteID == stats.NoteID {
			posts[i] = stats
			updated = true
			break
		}
	}
	if !updated {
		posts = append(posts, stats)
	}

	// 写入文件
	data, err := json.MarshalIndent(posts, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal posts data: %w", err)
	}

	return os.WriteFile(filePath, data, 0644)
}

// GetUserPosts 获取用户所有帖子
func (s *PostStore) GetUserPosts(userID string) ([]PostStats, error) {
	filePath := s.getUserFilePath(userID)

	data, err := os.ReadFile(filePath)
	if err != nil {
		if os.IsNotExist(err) {
			return []PostStats{}, nil
		}
		return nil, fmt.Errorf("failed to read posts data: %w", err)
	}

	var posts []PostStats
	if err := json.Unmarshal(data, &posts); err != nil {
		return nil, fmt.Errorf("failed to parse posts data: %w", err)
	}

	return posts, nil
}

// GetPostHistory 获取单个帖子的历史记录
func (s *PostStore) GetPostHistory(userID, noteID string) ([]PostStats, error) {
	posts, err := s.GetUserPosts(userID)
	if err != nil {
		return nil, err
	}

	var history []PostStats
	for _, post := range posts {
		if post.NoteID == noteID {
			history = append(history, post)
		}
	}

	return history, nil
}

// GetAnalytics 计算用户帖子分析
func (s *PostStore) GetAnalytics(userID string, feeds []Feed) (*PostAnalytics, error) {
	// 获取历史数据
	history, err := s.GetUserPosts(userID)
	if err != nil {
		return nil, err
	}

	// 构建历史查找表
	historyMap := make(map[string][]PostStats)
	for _, stat := range history {
		historyMap[stat.NoteID] = append(historyMap[stat.NoteID], stat)
	}

	// 计算统计摘要
	var totalLikes, totalCollects, totalComments int
	var topLikesNote, topCollectsNote string
	maxLikes, maxCollects := 0, 0

	// 合并当前 feeds 和历史数据
	allPosts := make(map[string]PostStats)

	// 添加历史数据
	for noteID, stats := range historyMap {
		for _, stat := range stats {
			allPosts[noteID] = stat
		}
	}

	// 更新为最新数据
	for _, feed := range feeds {
		noteID := feed.ID
		interact := feed.NoteCard.InteractInfo

		current := PostStats{
			NoteID:       noteID,
			RecordedAt:   time.Now(),
			LikedCount:   ParseCount(interact.LikedCount),
			CollectCount: ParseCount(interact.CollectedCount),
			CommentCount: ParseCount(interact.CommentCount),
			ShareCount:   ParseCount(interact.SharedCount),
		}

		// 保存到历史记录
		if err := s.SavePostStats(userID, current); err != nil {
			logrus.Warnf("Failed to save post stats: %v", err)
		}

		// 更新统计
		allPosts[noteID] = current
		totalLikes += current.LikedCount
		totalCollects += current.CollectCount
		totalComments += current.CommentCount

		if current.LikedCount > maxLikes {
			maxLikes = current.LikedCount
			topLikesNote = feed.NoteCard.DisplayTitle
		}
		if current.CollectCount > maxCollects {
			maxCollects = current.CollectCount
			topCollectsNote = feed.NoteCard.DisplayTitle
		}
	}

	// 计算摘要
	postCount := len(allPosts)
	var avgLikes, avgCollects, avgComments float64
	if postCount > 0 {
		avgLikes = float64(totalLikes) / float64(postCount)
		avgCollects = float64(totalCollects) / float64(postCount)
		avgComments = float64(totalComments) / float64(postCount)
	}

	// 生成趋势分析
	trendAnalysis := generateTrendAnalysis(historyMap, allPosts)

	return &PostAnalytics{
		NoteID: userID,
		CurrentStats: PostStats{
			RecordedAt: time.Now(),
		},
		History: history,
		StatsSummary: StatsSummary{
			TotalPosts:        postCount,
			AvgLikedCount:     avgLikes,
			AvgCollectCount:   avgCollects,
			AvgCommentCount:   avgComments,
			TopPostByLikes:   topLikesNote,
			TopPostByCollect: topCollectsNote,
		},
		TrendAnalysis: trendAnalysis,
	}, nil
}

// GetAllAnalytics 获取所有帖子的详细分析（用于返回给用户）
func (s *PostStore) GetAllAnalytics(userID string) ([]PostAnalytics, error) {
	posts, err := s.GetUserPosts(userID)
	if err != nil {
		return nil, err
	}

	var analytics []PostAnalytics
	for _, post := range posts {
		history, _ := s.GetPostHistory(userID, post.NoteID)
		prevCount := 0
		if len(history) > 1 {
			prevCount = history[len(history)-2].LikedCount
		}

		trend := "stable"
		if post.LikedCount > prevCount {
			trend = "up"
		} else if post.LikedCount < prevCount {
			trend = "down"
		}

		analytics = append(analytics, PostAnalytics{
			NoteID: post.NoteID,
			History: []PostStats{post},
			TrendAnalysis: trend,
		})
	}

	return analytics, nil
}

// ParseCount 解析互动数量字符串（导出供外部使用）
func ParseCount(s string) int {
	if s == "" {
		return 0
	}
	// 处理中文数字格式，如 "5万"、"1.2万"
	if strings.HasSuffix(s, "万") || strings.HasSuffix(s, "w") {
		num, err := strconv.ParseFloat(strings.TrimSuffix(strings.TrimSuffix(s, "万"), "w"), 64)
		if err == nil {
			return int(num * 10000)
		}
	}
	if strings.HasSuffix(s, "千") || strings.HasSuffix(s, "k") {
		num, err := strconv.ParseFloat(strings.TrimSuffix(strings.TrimSuffix(s, "千"), "k"), 64)
		if err == nil {
			return int(num * 1000)
		}
	}
	// 处理纯数字
	result, _ := strconv.Atoi(s)
	return result
}

// generateTrendAnalysis 生成趋势分析
func generateTrendAnalysis(historyMap map[string][]PostStats, current map[string]PostStats) string {
	upCount, downCount, stableCount := 0, 0, 0

	for noteID, currentStats := range current {
		history := historyMap[noteID]
		if len(history) == 0 {
			continue
		}

		lastStats := history[len(history)-1]
		if currentStats.LikedCount > lastStats.LikedCount {
			upCount++
		} else if currentStats.LikedCount < lastStats.LikedCount {
			downCount++
		} else {
			stableCount++
		}
	}

	total := upCount + downCount + stableCount
	if total == 0 {
		return "暂无历史数据对比"
	}

	upPercent := float64(upCount) / float64(total) * 100
	if upPercent > 60 {
		return "整体呈上升趋势 📈"
	} else if float64(downCount)/float64(total)*100 > 60 {
		return "整体呈下降趋势 📉"
	}
	return "整体保持稳定 ➡️"
}
