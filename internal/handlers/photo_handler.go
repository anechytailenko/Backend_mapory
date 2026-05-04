package handlers

import (
	"encoding/json"
	"log"
	"net/http"
	"strconv"

	"github.com/2026-SE520-Typescript/coursework-anechytailenko/internal/middleware"
	"github.com/2026-SE520-Typescript/coursework-anechytailenko/internal/service"
)

type PhotoHandler struct {
	service *service.PhotoService
}

func NewPhotoHandler(s *service.PhotoService) *PhotoHandler {
	return &PhotoHandler{service: s}
}


func (h *PhotoHandler) UpdateAlbum(w http.ResponseWriter, r *http.Request) {
	userID, _ := r.Context().Value(middleware.UserIDKey).(int)
	albumID, _ := strconv.Atoi(r.PathValue("id"))

	var req CreateAlbumRequest 
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid body", http.StatusBadRequest)
		return
	}

	if err := h.service.UpdateAlbum(userID, albumID, req.Title, req.Subtitle); err != nil {
		http.Error(w, "Update failed", http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusOK)
}


func (h *PhotoHandler) UploadToAlbum(w http.ResponseWriter, r *http.Request) {
	userID, _ := r.Context().Value(middleware.UserIDKey).(int)
	albumID, _ := strconv.Atoi(r.PathValue("id"))

	if err := r.ParseMultipartForm(32 << 20); err != nil {
		http.Error(w, "Parse error", http.StatusBadRequest)
		return
	}

	files := r.MultipartForm.File["photos"]
	city := r.FormValue("city")
	lat, _ := strconv.ParseFloat(r.FormValue("lat"), 64)
	lng, _ := strconv.ParseFloat(r.FormValue("lng"), 64)

	
	count, err := h.service.ProcessUpload(userID, &albumID, files, city, lat, lng)
	if err != nil {
		http.Error(w, "Upload failed", http.StatusInternalServerError)
		return
	}

	json.NewEncoder(w).Encode(map[string]interface{}{"count": count})
}



func (h *PhotoHandler) UploadPhotos(w http.ResponseWriter, r *http.Request) {
	userID, ok := r.Context().Value(middleware.UserIDKey).(int)
	if !ok {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	
	if err := r.ParseMultipartForm(32 << 20); err != nil {
		http.Error(w, "Failed to parse multipart form", http.StatusBadRequest)
		return
	}

	files := r.MultipartForm.File["photos"]
	if len(files) == 0 {
		http.Error(w, "No photos found in request", http.StatusBadRequest)
		return
	}

	city := r.FormValue("city")
	lat, _ := strconv.ParseFloat(r.FormValue("lat"), 64)
	lng, _ := strconv.ParseFloat(r.FormValue("lng"), 64)

	
	count, err := h.service.ProcessUpload(userID, nil, files, city, lat, lng)

	if err != nil {
		http.Error(w, "Upload failed: "+err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]interface{}{
		"message": "Photos uploaded successfully",
		"count":   count,
	})
}



func (h *PhotoHandler) GetUserPhotos(w http.ResponseWriter, r *http.Request) {
	userID, ok := r.Context().Value(middleware.UserIDKey).(int)
	if !ok {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	photos, err := h.service.GetUserPhotos(userID)
	if err != nil {
		http.Error(w, "Failed to fetch photos", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(photos)
}



func (h *PhotoHandler) GetAlbumPhotos(w http.ResponseWriter, r *http.Request) {
	userID, ok := r.Context().Value(middleware.UserIDKey).(int)
	if !ok {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	
	albumIDStr := r.PathValue("id")
	albumID, err := strconv.Atoi(albumIDStr)
	if err != nil {
		http.Error(w, "Invalid album ID", http.StatusBadRequest)
		return
	}

	photos, err := h.service.GetAlbumPhotos(userID, albumID)
	if err != nil {
		log.Printf("[PhotoHandler] Error fetching album photos: %v", err)
		http.Error(w, "Failed to fetch photos", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(photos)
}


func (h *PhotoHandler) ClearPhotos(w http.ResponseWriter, r *http.Request) {
	userID, ok := r.Context().Value(middleware.UserIDKey).(int)
	if !ok {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	if err := h.service.ClearUserPhotos(userID); err != nil {
		http.Error(w, "Failed to clear photos", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{
		"message": "Temporary gallery cleared",
	})
}

type CreateAlbumRequest struct {
	Title    string `json:"title"`
	Subtitle string `json:"subtitle"`
}


func (h *PhotoHandler) CreateAlbum(w http.ResponseWriter, r *http.Request) {
	userID, ok := r.Context().Value(middleware.UserIDKey).(int)
	if !ok {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	var req CreateAlbumRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	if req.Title == "" {
		http.Error(w, "Title is required", http.StatusBadRequest)
		return
	}

	albumID, err := h.service.SaveAlbum(userID, req.Title, req.Subtitle)
	if err != nil {
		log.Printf("[PhotoHandler] Error saving album: %v", err)
		http.Error(w, "Failed to save album", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]interface{}{
		"message": "Album created successfully",
		"albumId": albumID,
	})
}


func (h *PhotoHandler) GetAlbums(w http.ResponseWriter, r *http.Request) {
	userID, ok := r.Context().Value(middleware.UserIDKey).(int)
	if !ok {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	albums, err := h.service.GetUserAlbums(userID)
	if err != nil {
		log.Printf("[PhotoHandler] Error fetching albums: %v", err)
		http.Error(w, "Failed to fetch albums", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(albums)
}


func (h *PhotoHandler) GetMarkers(w http.ResponseWriter, r *http.Request) {
	userID, ok := r.Context().Value(middleware.UserIDKey).(int)
	if !ok {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	markers, err := h.service.GetUserMarkers(userID)
	if err != nil {
		log.Printf("[PhotoHandler] Error fetching markers: %v", err)
		http.Error(w, "Failed to fetch markers", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(markers)
}


func (h *PhotoHandler) GetAlbumsByLocation(w http.ResponseWriter, r *http.Request) {
	userID, ok := r.Context().Value(middleware.UserIDKey).(int)
	if !ok {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	latStr := r.URL.Query().Get("lat")
	lngStr := r.URL.Query().Get("lng")

	lat, errLat := strconv.ParseFloat(latStr, 64)
	lng, errLng := strconv.ParseFloat(lngStr, 64)

	if errLat != nil || errLng != nil {
		http.Error(w, "Invalid coordinates", http.StatusBadRequest)
		return
	}

	albums, err := h.service.GetAlbumsByLocation(userID, lat, lng)
	if err != nil {
		log.Printf("[PhotoHandler] Error fetching albums by location: %v", err)
		http.Error(w, "Failed to fetch filtered albums", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(albums)
}

func (h *PhotoHandler) ToggleFavorite(w http.ResponseWriter, r *http.Request) {
	userID, ok := r.Context().Value(middleware.UserIDKey).(int)
	if !ok {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	photoIDStr := r.PathValue("id")
	photoID, err := strconv.Atoi(photoIDStr)
	if err != nil {
		http.Error(w, "Invalid photo ID", http.StatusBadRequest)
		return
	}

	isStarred, err := h.service.TogglePhotoFavorite(userID, photoID)
	if err != nil {
		http.Error(w, "Failed to toggle favorite", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"isStarred": isStarred,
	})
}

func (h *PhotoHandler) DeletePhoto(w http.ResponseWriter, r *http.Request) {
	userID, _ := r.Context().Value(middleware.UserIDKey).(int)

	
	photoID, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		http.Error(w, "Invalid photo ID", http.StatusBadRequest)
		return
	}

	if err := h.service.DeletePhoto(userID, photoID); err != nil {
		log.Printf("[PhotoHandler] Delete failed: %v", err)
		http.Error(w, "Failed to delete photo", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{"message": "Photo deleted successfully"})
}

type AddCommentRequest struct {
	Text string `json:"text"`
}




func (h *PhotoHandler) GetComments(w http.ResponseWriter, r *http.Request) {
	photoID, _ := strconv.Atoi(r.PathValue("id"))

	comments, err := h.service.GetComments(photoID)
	if err != nil {
		
		log.Printf("[ERROR] GetComments failed for photo %d: %v", photoID, err)

		http.Error(w, "Failed to fetch comments", http.StatusInternalServerError)
		return
	}
	json.NewEncoder(w).Encode(comments)
}


func (h *PhotoHandler) PostComment(w http.ResponseWriter, r *http.Request) {
	userID, _ := r.Context().Value(middleware.UserIDKey).(int)
	photoID, _ := strconv.Atoi(r.PathValue("id"))

	var req AddCommentRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request", http.StatusBadRequest)
		return
	}

	newComment, err := h.service.AddComment(userID, photoID, req.Text)
	if err != nil {
		http.Error(w, "Failed to post comment", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(newComment) 
}

type InviteRequest struct {
	Email string `json:"email"`
}


func (h *PhotoHandler) GetCollaborators(w http.ResponseWriter, r *http.Request) {
	albumID, _ := strconv.Atoi(r.PathValue("id"))

	collaborators, err := h.service.GetCollaborators(albumID)
	if err != nil {
		http.Error(w, "Failed to fetch collaborators", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(collaborators)
}


func (h *PhotoHandler) AddCollaborator(w http.ResponseWriter, r *http.Request) {
	albumID, _ := strconv.Atoi(r.PathValue("id"))

	var req InviteRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid email format", http.StatusBadRequest)
		return
	}

	if err := h.service.AddCollaborator(albumID, req.Email); err != nil {
		http.Error(w, "Failed to invite user", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]string{"message": "User invited successfully"})
}




func (h *PhotoHandler) DownloadPhoto(w http.ResponseWriter, r *http.Request) {
	userID, ok := r.Context().Value(middleware.UserIDKey).(int)
	if !ok || userID == 0 {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	
	photoIDStr := r.PathValue("id")
	photoID, err := strconv.Atoi(photoIDStr)
	if err != nil || photoID <= 0 {
		http.Error(w, "Invalid photo ID", http.StatusBadRequest)
		return
	}

	
	filePath, fileName, err := h.service.GetPhotoPath(userID, photoID)
	if err != nil {
		log.Printf("[PhotoHandler] Download failed for photo %d: %v", photoID, err)
		http.Error(w, "File not found", http.StatusNotFound)
		return
	}

	
	w.Header().Set("Content-Disposition", "attachment; filename=\""+fileName+"\"")
	w.Header().Set("Content-Type", "application/octet-stream")

	
	http.ServeFile(w, r, filePath)
}
