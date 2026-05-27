package service

import (
	"blog/internal/models"
	"blog/internal/repository"
	"bytes"
	"fmt"
	"regexp"
	"strings"

	"github.com/google/uuid"
	"github.com/microcosm-cc/bluemonday"
	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/extension"
	"github.com/yuin/goldmark/renderer/html"
)

type PostService struct {
	postRepo  repository.PostRepository
	userRepo  repository.UserRepository
	md        goldmark.Markdown
	sanitizer *bluemonday.Policy
}

func NewPostService(postRepo repository.PostRepository, userRepo repository.UserRepository) *PostService {
	md := goldmark.New(
		goldmark.WithExtensions(extension.GFM),
		goldmark.WithRendererOptions(html.WithUnsafe()),
	)
	policy := bluemonday.UGCPolicy()
	policy.AllowAttrs("class").OnElements("code", "pre")
	return &PostService{postRepo: postRepo, userRepo: userRepo, md: md, sanitizer: policy}
}

func (s *PostService) RenderMarkdown(mdText string) string {
	var buf bytes.Buffer
	if err := s.md.Convert([]byte(mdText), &buf); err != nil {
		return mdText
	}
	return s.sanitizer.Sanitize(buf.String())
}

var translitMap = map[rune]string{
    'а': "a", 'б': "b", 'в': "v", 'г': "g", 'д': "d", 'е': "e", 'ё': "yo",
    'ж': "zh", 'з': "z", 'и': "i", 'й': "j", 'к': "k", 'л': "l", 'м': "m",
    'н': "n", 'о': "o", 'п': "p", 'р': "r", 'с': "s", 'т': "t", 'у': "u",
    'ф': "f", 'х': "kh", 'ц': "ts", 'ч': "ch", 'ш': "sh", 'щ': "sch",
    'ъ': "", 'ы': "y", 'ь': "", 'э': "e", 'ю': "yu", 'я': "ya",
}

func (s *PostService) generateSlug(title string, userID uuid.UUID) string {
    slug := strings.ToLower(title)
    var b strings.Builder
    for _, r := range slug {
        if t, ok := translitMap[r]; ok {
            b.WriteString(t)
        } else if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') {
            b.WriteRune(r)
        } else if r == ' ' || r == '-' || r == '_' {
            b.WriteRune('-')
        }
    }
    result := strings.Trim(b.String(), "-")
    result = regexp.MustCompile(`-+`).ReplaceAllString(result, "-")
    if result == "" {
        result = fmt.Sprintf("post-%s", userID.String()[:8])
    }
    return result
}

func (s *PostService) Create(p *models.Post) error {
	if err := p.Validate(); err != nil {
		return err
	}
	baseSlug := s.generateSlug(p.Title, p.UserID)
	p.BodyHTML = s.RenderMarkdown(p.BodyMD)
	if p.Status == "" {
		p.Status = "draft"
	}
	for i := 0; i < 10; i++ {
		if i == 0 {
			p.Slug = baseSlug
		} else {
			p.Slug = fmt.Sprintf("%s-%d", baseSlug, i+1)
		}
		p.ID = uuid.Nil
		err := s.postRepo.Create(p)
		if err == nil {
			return nil
		}
		if strings.Contains(err.Error(), "duplicate key") || strings.Contains(err.Error(), "unique") {
			continue
		}
		return err
	}
	return fmt.Errorf("failed to generate unique slug")
}

func (s *PostService) Update(p *models.Post) error {
	if err := p.Validate(); err != nil {
		return err
	}
	p.BodyHTML = s.RenderMarkdown(p.BodyMD)
	return s.postRepo.Update(p)
}

func (s *PostService) Delete(id uuid.UUID) error {
	return s.postRepo.Delete(id)
}

func (s *PostService) GetFeed(userID uuid.UUID, cursor models.Cursor) ([]*models.Post, error) {
	return s.postRepo.ListFeed(userID, cursor)
}

func (s *PostService) GetPostsByUser(userID uuid.UUID, cursor models.Cursor) ([]*models.Post, error) {
	return s.postRepo.ListByUser(userID, cursor)
}

func (s *PostService) GetBySlug(username, slug string) (*models.Post, error) {
	return s.postRepo.GetBySlug(username, slug)
}

func (s *PostService) GetByID(id uuid.UUID) (*models.Post, error) {
	return s.postRepo.GetByID(id)
}

func (s *PostService) FilterByTag(tag string, cursor models.Cursor) ([]*models.Post, error) {
	return s.postRepo.FilterByTag(tag, cursor)
}
