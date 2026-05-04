package main

import (
	"database/sql"
	"log"
	"net/http"
	"time"

	"github.com/2026-SE520-Typescript/coursework-anechytailenko/internal/handlers"
	"github.com/2026-SE520-Typescript/coursework-anechytailenko/internal/middleware"
	"github.com/2026-SE520-Typescript/coursework-anechytailenko/internal/repository"
	"github.com/2026-SE520-Typescript/coursework-anechytailenko/internal/service"
	_ "github.com/lib/pq"
)

func enableCORS(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")

		w.Header().Set("Access-Control-Allow-Methods", "POST, GET, OPTIONS, PUT, DELETE, PATCH")

		w.Header().Set("Access-Control-Allow-Headers", "Accept, Content-Type, Content-Length, Authorization")

		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusOK)
			return
		}
		next.ServeHTTP(w, r)
	})
}
func main() {

	connStr := "postgres://postgres:postgres@db:5432/mapory?sslmode=disable"

	var db *sql.DB
	var err error

	for i := 1; i <= 5; i++ {
		db, err = sql.Open("postgres", connStr)
		if err == nil {
			err = db.Ping()
			if err == nil {
				log.Println(" Successfully connected to the Database!")
				break
			}
		}
		log.Printf("⏳ Database connection attempt %d/5 failed. Retrying in 2 seconds...\n", i)
		time.Sleep(2 * time.Second)
	}

	if err != nil {
		log.Fatal("Critical Error: Could not connect to DB after multiple attempts:", err)
	}
	defer db.Close()

	userRepo := repository.NewUserRepository(db)
	photoRepo := repository.NewPhotoRepository(db)

	authService := service.NewAuthService(userRepo)
	userService := service.NewUserService(userRepo)
	photoService := service.NewPhotoService(photoRepo, "./uploads/photos")

	authHandler := handlers.NewAuthHandler(authService)
	userHandler := handlers.NewUserHandler(userService)
	photoHandler := handlers.NewPhotoHandler(photoService)

	mux := http.NewServeMux()

	mux.HandleFunc("POST /api/signup", authHandler.HandleSignup)
	mux.HandleFunc("POST /api/login", authHandler.HandleLogin)

	mux.Handle("POST /api/albums", middleware.AuthMiddleware(http.HandlerFunc(photoHandler.CreateAlbum)))
	mux.Handle("GET /api/albums", middleware.AuthMiddleware(http.HandlerFunc(photoHandler.GetAlbums)))
	mux.Handle("GET /api/albums/location", middleware.AuthMiddleware(http.HandlerFunc(photoHandler.GetAlbumsByLocation)))

	mux.Handle("GET /api/albums/{id}/photos", middleware.AuthMiddleware(http.HandlerFunc(photoHandler.GetAlbumPhotos)))

	mux.Handle("GET /api/photos/markers", middleware.AuthMiddleware(http.HandlerFunc(photoHandler.GetMarkers)))

	mux.Handle("PUT /api/albums/{id}", middleware.AuthMiddleware(http.HandlerFunc(photoHandler.UpdateAlbum)))

	mux.Handle("DELETE /api/photos/{id}", middleware.AuthMiddleware(http.HandlerFunc(photoHandler.DeletePhoto)))

	mux.Handle("POST /api/albums/{id}/photos", middleware.AuthMiddleware(http.HandlerFunc(photoHandler.UploadToAlbum)))

	mux.Handle("GET /api/photos", middleware.AuthMiddleware(http.HandlerFunc(photoHandler.GetUserPhotos)))
	mux.Handle("POST /api/photos/upload", middleware.AuthMiddleware(http.HandlerFunc(photoHandler.UploadPhotos)))
	mux.Handle("DELETE /api/photos/clear", middleware.AuthMiddleware(http.HandlerFunc(photoHandler.ClearPhotos)))

	mux.Handle("GET /api/photos/{id}/comments", middleware.AuthMiddleware(http.HandlerFunc(photoHandler.GetComments)))
	mux.Handle("POST /api/photos/{id}/comments", middleware.AuthMiddleware(http.HandlerFunc(photoHandler.PostComment)))

	mux.Handle("PATCH /api/photos/{id}/favorite", middleware.AuthMiddleware(http.HandlerFunc(photoHandler.ToggleFavorite)))

	mux.Handle("GET /api/user/sidebar", middleware.AuthMiddleware(http.HandlerFunc(userHandler.HandleSidebarContext)))

	mux.Handle("GET /api/albums/{id}/collaborators", middleware.AuthMiddleware(http.HandlerFunc(photoHandler.GetCollaborators)))
	mux.Handle("POST /api/albums/{id}/collaborators", middleware.AuthMiddleware(http.HandlerFunc(photoHandler.AddCollaborator)))

	mux.Handle("GET /api/users", middleware.AuthMiddleware(http.HandlerFunc(userHandler.HandleGetAllUsers)))

	mux.Handle("GET /api/photos/{id}/download", middleware.AuthMiddleware(http.HandlerFunc(photoHandler.DownloadPhoto)))

	fs := http.FileServer(http.Dir("./uploads"))
	mux.Handle("GET /uploads/", http.StripPrefix("/uploads/", fs))

	log.Println("Server is running on port 8080...")

	if err := http.ListenAndServe(":8080", enableCORS(mux)); err != nil {
		log.Fatal("Server failed to start:", err)
	}
}
