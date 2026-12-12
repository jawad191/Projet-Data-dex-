package main

import (
    "datadex-mangadex/internal/api"
    "datadex-mangadex/internal/service"
    "datadex-mangadex/internal/store"
    "html/template"
    "log"
    "net/http"
    "path/filepath"
    "strconv"
    "strings"
)

type App struct {
    client    *api.Client
    favorites *store.FavoriteStore
    templates map[string]*template.Template
}

func loadTemplates() (map[string]*template.Template, error) {
    pages := []string{
        "home.html",
        "collection.html",
        "detail.html",
        "search.html",
        "favorites.html",
        "about.html",
        "error.html",
    }
    funcs := template.FuncMap{
        "add": func(a, b int) int { return a + b },
        "sub": func(a, b int) int { return a - b },
    }
    base := filepath.Join("web", "templates", "layout.html")
    out := make(map[string]*template.Template, len(pages))
    for _, p := range pages {
        t, err := template.New("layout.html").Funcs(funcs).ParseFiles(base, filepath.Join("web", "templates", p))
        if err != nil {
            return nil, err
        }
        out[p] = t
    }
    return out, nil
}

func (a *App) render(w http.ResponseWriter, page string, data map[string]any) {
    if err := a.templates[page].ExecuteTemplate(w, "layout", data); err != nil {
        log.Printf("template render error (%s): %v", page, err)
        a.renderError(w, http.StatusInternalServerError, "Erreur interne lors de l'affichage de la page.")
    }
}

func (a *App) renderError(w http.ResponseWriter, status int, msg string) {
    w.WriteHeader(status)
    if t, ok := a.templates["error.html"]; ok {
        _ = t.ExecuteTemplate(w, "layout", map[string]any{
            "Title":   "Erreur — MangaDex DataDex",
            "Status":  status,
            "Message": msg,
        })
        return
    }
    http.Error(w, msg, status)
}

func main() {
    tmpls, err := loadTemplates()
    if err != nil {
        log.Fatalf("impossible de charger les templates : %v", err)
    }
    favStore, err := store.NewFavoriteStore(filepath.Join("data", "favorites.json"))
    if err != nil {
        log.Fatalf("impossible d'initialiser les favoris : %v", err)
    }

    app := &App{
        client:    api.NewClient(),
        favorites: favStore,
        templates: tmpls,
    }

    mux := http.NewServeMux()
    mux.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir("web/static"))))

    mux.HandleFunc("/cover", func(w http.ResponseWriter, r *http.Request) {
        id := strings.TrimSpace(r.URL.Query().Get("id"))
        file := strings.TrimSpace(r.URL.Query().Get("file"))
        if id == "" || file == "" {
            http.NotFound(w, r)
            return
        }
        if err := app.client.ProxyCover(w, id, file); err != nil {
            http.NotFound(w, r)
        }
    })

    mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
        if r.URL.Path != "/" {
            app.renderError(w, http.StatusNotFound, "Cette page n'existe pas.")
            return
        }
        items, err := app.client.FetchCollection()
        if err != nil {
            app.renderError(w, http.StatusBadGateway, err.Error())
            return
        }
        featured := items
        if len(featured) > 6 {
            featured = featured[:6]
        }
        app.render(w, "home.html", map[string]any{
            "Title":    "Accueil — MangaDex DataDex",
            "Featured": featured,
            "Total":    len(items),
        })
    })

    mux.HandleFunc("/collection", func(w http.ResponseWriter, r *http.Request) {
        items, err := app.client.FetchCollection()
        if err != nil {
            app.renderError(w, http.StatusBadGateway, err.Error())
            return
        }
        status := r.URL.Query().Get("status")
        demographic := r.URL.Query().Get("demographic")
        rating := r.URL.Query().Get("rating")

        page, _ := strconv.Atoi(r.URL.Query().Get("page"))
        pageSize, _ := strconv.Atoi(r.URL.Query().Get("size"))
        if pageSize != 10 && pageSize != 20 && pageSize != 30 {
            pageSize = 10
        }

        filtered := service.FilterManga(items, status, demographic, rating)
        paged, currentPage, totalPages, pages := service.PaginateManga(filtered, page, pageSize)

        app.render(w, "collection.html", map[string]any{
            "Title":         "Collection — MangaDex DataDex",
            "Mangas":        paged,
            "TotalFiltered": len(filtered),
            "Status":        status,
            "Demographic":   demographic,
            "Rating":        rating,
            "Page":          currentPage,
            "PageSize":      pageSize,
            "TotalPages":    totalPages,
            "Pages":         pages,
        })
    })

    mux.HandleFunc("/search", func(w http.ResponseWriter, r *http.Request) {
        q := r.URL.Query().Get("q")
        items, err := app.client.FetchCollection()
        if err != nil {
            app.renderError(w, http.StatusBadGateway, err.Error())
            return
        }
        var results []api.MangaItem
        if strings.TrimSpace(q) != "" {
            results = service.SearchManga(items, q)
        }
        app.render(w, "search.html", map[string]any{
            "Title":   "Recherche — MangaDex DataDex",
            "Query":   q,
            "Results": results,
        })
    })

    mux.HandleFunc("/manga/", func(w http.ResponseWriter, r *http.Request) {
        id := strings.TrimPrefix(r.URL.Path, "/manga/")
        id = strings.TrimSpace(id)
        if id == "" || strings.Contains(id, "/") {
            app.renderError(w, http.StatusNotFound, "Manga introuvable.")
            return
        }
        manga, err := app.client.FetchMangaByID(id)
        if err != nil {
            app.renderError(w, http.StatusBadGateway, err.Error())
            return
        }
        volumes, chapters, _ := app.client.FetchMangaAggregate(id)
        stats, _ := app.client.FetchMangaStats(id)

        app.render(w, "detail.html", map[string]any{
            "Title":      manga.DisplayTitle() + " — MangaDex DataDex",
            "Manga":      manga,
            "Volumes":    volumes,
            "Chapters":   chapters,
            "Stats":      stats,
            "IsFavorite": app.favorites.IsFavorite(id),
        })
    })

    mux.HandleFunc("/favorites", func(w http.ResponseWriter, r *http.Request) {
        ids := app.favorites.List()
        items, err := app.client.FetchCollection()
        if err != nil {
            app.renderError(w, http.StatusBadGateway, err.Error())
            return
        }
        byID := make(map[string]api.MangaItem, len(items))
        for _, it := range items {
            byID[it.ID] = it
        }
        favMangas := make([]api.MangaItem, 0, len(ids))
        for _, id := range ids {
            if m, ok := byID[id]; ok {
                favMangas = append(favMangas, m)
            } else if m, err := app.client.FetchMangaByID(id); err == nil {
                favMangas = append(favMangas, m)
            }
        }
        app.render(w, "favorites.html", map[string]any{
            "Title":  "Favoris — MangaDex DataDex",
            "Mangas": favMangas,
        })
    })

    mux.HandleFunc("/favorites/add", func(w http.ResponseWriter, r *http.Request) {
        if r.Method != http.MethodPost {
            app.renderError(w, http.StatusMethodNotAllowed, "Méthode non autorisée.")
            return
        }
        id := strings.TrimSpace(r.FormValue("id"))
        if err := app.favorites.Add(id); err != nil {
            app.renderError(w, http.StatusBadRequest, err.Error())
            return
        }
        http.Redirect(w, r, "/favorites", http.StatusSeeOther)
    })

    mux.HandleFunc("/favorites/remove", func(w http.ResponseWriter, r *http.Request) {
        if r.Method != http.MethodPost {
            app.renderError(w, http.StatusMethodNotAllowed, "Méthode non autorisée.")
            return
        }
        id := strings.TrimSpace(r.FormValue("id"))
        if err := app.favorites.Remove(id); err != nil {
            app.renderError(w, http.StatusBadRequest, err.Error())
            return
        }
        http.Redirect(w, r, "/favorites", http.StatusSeeOther)
    })

    mux.HandleFunc("/about", func(w http.ResponseWriter, r *http.Request) {
        app.render(w, "about.html", map[string]any{
            "Title": "À propos & FAQ — MangaDex DataDex",
        })
    })

    log.Println("Serveur MangaDex DataDex démarré sur http://localhost:8080")
    log.Fatal(http.ListenAndServe(":8080", mux))
}
