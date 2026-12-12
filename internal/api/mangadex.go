package api

import (
    "encoding/json"
    "fmt"
    "io"
    "net/http"
    "strings"
    "sync"
    "time"
)

const (
    BaseAPIURL    = "https://api.mangadex.org"
    BaseUploadURL = "https://uploads.mangadex.org"
    UserAgent     = "DataDex-Ynov-StudentProject/1.0"
)

type Client struct {
    httpClient *http.Client
    mu         sync.RWMutex
    cachedList []MangaItem
    cachedAt   time.Time
}

func NewClient() *Client {
    return &Client{
        httpClient: &http.Client{Timeout: 12 * time.Second},
    }
}

type MangaListResponse struct {
    Result string      `json:"result"`
    Data   []MangaItem `json:"data"`
    Limit  int         `json:"limit"`
    Offset int         `json:"offset"`
    Total  int         `json:"total"`
}

type MangaSingleResponse struct {
    Result string    `json:"result"`
    Data   MangaItem `json:"data"`
}

type MangaItem struct {
    ID            string          `json:"id"`
    Type          string          `json:"type"`
    Attributes    MangaAttributes `json:"attributes"`
    Relationships []Relationship  `json:"relationships"`
}

type MangaAttributes struct {
    Title                  map[string]string   `json:"title"`
    AltTitles              []map[string]string `json:"altTitles"`
    Description            map[string]string   `json:"description"`
    Status                 string              `json:"status"`
    Year                   int                 `json:"year"`
    ContentRating          string              `json:"contentRating"`
    PublicationDemographic string              `json:"publicationDemographic"`
    OriginalLanguage       string              `json:"originalLanguage"`
    Links                  map[string]string   `json:"links"`
    CreatedAt              string              `json:"createdAt"`
    UpdatedAt              string              `json:"updatedAt"`
}

type Relationship struct {
    ID         string         `json:"id"`
    Type       string         `json:"type"`
    Attributes map[string]any `json:"attributes,omitempty"`
}

type StatisticsResponse struct {
    Result     string                `json:"result"`
    Statistics map[string]MangaStats `json:"statistics"`
}

type MangaStats struct {
    Comments *CommentStats `json:"comments"`
}

type CommentStats struct {
    ThreadID     int `json:"threadId"`
    RepliesCount int `json:"repliesCount"`
}

type AggregateResponse struct {
    Result  string                     `json:"result"`
    Volumes map[string]VolumeAggregate `json:"volumes"`
}

type VolumeAggregate struct {
    Volume   string                      `json:"volume"`
    Count    int                         `json:"count"`
    Chapters map[string]ChapterAggregate `json:"chapters"`
}

type ChapterAggregate struct {
    Chapter string `json:"chapter"`
    ID      string `json:"id"`
    Count   int    `json:"count"`
}

func (m MangaItem) DisplayTitle() string {
    for _, lang := range []string{"en", "fr", "ja-ro"} {
        if t, ok := m.Attributes.Title[lang]; ok && strings.TrimSpace(t) != "" {
            return t
        }
    }
    for _, t := range m.Attributes.Title {
        if strings.TrimSpace(t) != "" {
            return t
        }
    }
    return "Sans titre"
}

func (m MangaItem) DisplayDescription() string {
    for _, lang := range []string{"fr", "en"} {
        if d, ok := m.Attributes.Description[lang]; ok && strings.TrimSpace(d) != "" {
            return d
        }
    }
    for _, d := range m.Attributes.Description {
        if strings.TrimSpace(d) != "" {
            return d
        }
    }
    return "Aucune description disponible."
}

func (m MangaItem) AuthorName() string {
    for _, rel := range m.Relationships {
        if rel.Type == "author" && rel.Attributes != nil {
            if name, ok := rel.Attributes["name"].(string); ok && name != "" {
                return name
            }
        }
    }
    return "Inconnu"
}

func (m MangaItem) CoverFileName() string {
    for _, rel := range m.Relationships {
        if rel.Type == "cover_art" && rel.Attributes != nil {
            if fn, ok := rel.Attributes["fileName"].(string); ok && fn != "" {
                return fn
            }
        }
    }
    return ""
}

func (c *Client) getJSON(fullURL string, target any) error {
    req, err := http.NewRequest(http.MethodGet, fullURL, nil)
    if err != nil {
        return fmt.Errorf("création requête impossible : %w", err)
    }
    req.Header.Set("User-Agent", UserAgent)
    req.Header.Set("Accept", "application/json")

    resp, err := c.httpClient.Do(req)
    if err != nil {
        return fmt.Errorf("API MangaDex inaccessible : %w", err)
    }
    defer resp.Body.Close()

    if resp.StatusCode == http.StatusTooManyRequests {
        return fmt.Errorf("limite de requêtes MangaDex atteinte (HTTP 429), réessayez dans quelques secondes")
    }
    if resp.StatusCode < http.StatusOK || resp.StatusCode >= http.StatusMultipleChoices {
        return fmt.Errorf("réponse inattendue de MangaDex (HTTP %d)", resp.StatusCode)
    }

    body, err := io.ReadAll(resp.Body)
    if err != nil {
        return fmt.Errorf("lecture de la réponse impossible : %w", err)
    }
    if err := json.Unmarshal(body, target); err != nil {
        return fmt.Errorf("décodage JSON impossible : %w", err)
    }
    return nil
}

func (c *Client) FetchCollection() ([]MangaItem, error) {
    c.mu.RLock()
    if len(c.cachedList) > 0 && time.Since(c.cachedAt) < 2*time.Minute {
        out := make([]MangaItem, len(c.cachedList))
        copy(out, c.cachedList)
        c.mu.RUnlock()
        return out, nil
    }
    c.mu.RUnlock()

    endpoint := BaseAPIURL + "/manga?limit=60&includes[]=cover_art&includes[]=author&includes[]=artist"
    var parsed MangaListResponse
    if err := c.getJSON(endpoint, &parsed); err != nil {
        return nil, err
    }

    c.mu.Lock()
    c.cachedList = parsed.Data
    c.cachedAt = time.Now()
    c.mu.Unlock()

    return parsed.Data, nil
}

func (c *Client) FetchMangaByID(id string) (MangaItem, error) {
    endpoint := fmt.Sprintf("%s/manga/%s?includes[]=cover_art&includes[]=author&includes[]=artist", BaseAPIURL, id)
    var parsed MangaSingleResponse
    if err := c.getJSON(endpoint, &parsed); err != nil {
        return MangaItem{}, err
    }
    return parsed.Data, nil
}

func (c *Client) FetchMangaStats(id string) (*CommentStats, error) {
    endpoint := fmt.Sprintf("%s/statistics/manga/%s", BaseAPIURL, id)
    var parsed StatisticsResponse
    if err := c.getJSON(endpoint, &parsed); err != nil {
        return nil, err
    }
    if stat, ok := parsed.Statistics[id]; ok {
        return stat.Comments, nil
    }
    return nil, nil
}

func (c *Client) FetchMangaAggregate(id string) (int, int, error) {
    endpoint := fmt.Sprintf("%s/manga/%s/aggregate", BaseAPIURL, id)
    var parsed AggregateResponse
    if err := c.getJSON(endpoint, &parsed); err != nil {
        return 0, 0, err
    }
    totalVolumes := len(parsed.Volumes)
    totalChapters := 0
    for _, v := range parsed.Volumes {
        totalChapters += len(v.Chapters)
    }
    return totalVolumes, totalChapters, nil
}

func (c *Client) ProxyCover(w http.ResponseWriter, mangaID, fileName string) error {
    coverURL := fmt.Sprintf("%s/covers/%s/%s.256.jpg", BaseUploadURL, mangaID, fileName)
    req, err := http.NewRequest(http.MethodGet, coverURL, nil)
    if err != nil {
        return err
    }
    req.Header.Set("User-Agent", UserAgent)

    resp, err := c.httpClient.Do(req)
    if err != nil {
        return err
    }
    defer resp.Body.Close()

    if resp.StatusCode != http.StatusOK {
        return fmt.Errorf("cover HTTP %d", resp.StatusCode)
    }
    if ct := resp.Header.Get("Content-Type"); ct != "" {
        w.Header().Set("Content-Type", ct)
    }
    w.Header().Set("Cache-Control", "public, max-age=3600")
    _, err = io.Copy(w, resp.Body)
    return err
}
