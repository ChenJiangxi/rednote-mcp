package xiaohongshu

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/go-rod/rod"
)

// PostAnalyticsAction 帖子分析动作
type PostAnalyticsAction struct {
	page *rod.Page
}

// NewPostAnalyticsAction 创建帖子分析动作
func NewPostAnalyticsAction(page *rod.Page) *PostAnalyticsAction {
	return &PostAnalyticsAction{page: page.Timeout(60 * time.Second)}
}

// UserPosts 获取当前登录用户的所有帖子
func (p *PostAnalyticsAction) UserPosts(ctx context.Context) ([]Feed, error) {
	page := p.page.Context(ctx)

	// 导航到用户主页
	page.MustNavigate("https://www.xiaohongshu.com")
	page.MustWaitStable()

	// 通过侧边栏导航到个人主页
	navigate := NewNavigate(page)
	if err := navigate.ToProfilePage(ctx); err != nil {
		return nil, fmt.Errorf("failed to navigate to profile page: %w", err)
	}

	// 等待页面加载
	page.MustWaitStable()
	page.MustWait(`() => window.__INITIAL_STATE__ !== undefined`)

	// 获取帖子数据
	result := page.MustEval(`() => {
		if (window.__INITIAL_STATE__ &&
		    window.__INITIAL_STATE__.user &&
		    window.__INITIAL_STATE__.user.notes) {
			const notes = window.__INITIAL_STATE__.user.notes;
			const data = notes.value !== undefined ? notes.value : notes._value;
			if (data) {
				return JSON.stringify(data);
			}
		}
		return "";
	}`).String()

	if result == "" {
		return nil, fmt.Errorf("user.notes not found in __INITIAL_STATE__")
	}

	// 解析帖子数据（双重数组）
	var notesFeeds [][]Feed
	if err := json.Unmarshal([]byte(result), &notesFeeds); err != nil {
		return nil, fmt.Errorf("failed to unmarshal notes: %w", err)
	}

	// 展平双重数组
	var allFeeds []Feed
	for _, feeds := range notesFeeds {
		if len(feeds) > 0 {
			allFeeds = append(allFeeds, feeds...)
		}
	}

	return allFeeds, nil
}

// PostDetail 获取单个帖子的详细信息
func (p *PostAnalyticsAction) PostDetail(ctx context.Context, noteID, xsecToken string) (*FeedDetail, error) {
	page := p.page.Context(ctx)

	// 导航到帖子详情页
	detailURL := fmt.Sprintf("https://www.xiaohongshu.com/explore/%s?xsec_token=%s", noteID, xsecToken)
	page.MustNavigate(detailURL)
	page.MustWaitStable()
	page.MustWait(`() => window.__INITIAL_STATE__ !== undefined`)

	// 获取帖子详情
	result := page.MustEval(`() => {
		if (window.__INITIAL_STATE__ &&
		    window.__INITIAL_STATE__.note &&
		    window.__INITIAL_STATE__.note.note) {
			const note = window.__INITIAL_STATE__.note.note;
			const data = note.value !== undefined ? note.value : note._value;
			if (data) {
				return JSON.stringify(data);
			}
		}
		return "";
	}`).String()

	if result == "" {
		return nil, fmt.Errorf("note.note not found in __INITIAL_STATE__")
	}

	var detail FeedDetail
	if err := json.Unmarshal([]byte(result), &detail); err != nil {
		return nil, fmt.Errorf("failed to unmarshal note detail: %w", err)
	}

	return &detail, nil
}
