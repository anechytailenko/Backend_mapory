package service

import (
	"fmt"
	"io"
	"log"
	"mime/multipart"
	"net/http" 
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/2026-SE520-Typescript/coursework-anechytailenko/internal/repository"
)


type PhotoService struct {
	repo      *repository.PhotoRepository
	uploadDir string
}


func NewPhotoService(repo *repository.PhotoRepository, uploadDir string) *PhotoService {
	return &PhotoService{
		repo:      repo,
		uploadDir: uploadDir,
	}
}


func (s *PhotoService) ProcessUpload(userID int, albumID *int, files []*multipart.FileHeader, city string, lat, lng float64) (int, error) {
	os.MkdirAll(s.uploadDir, os.ModePerm)
	uploadedCount := 0

	for _, fileHeader := range files {
		file, err := fileHeader.Open()
		if err != nil {
			return uploadedCount, err
		}
		defer file.Close()

		buffer := make([]byte, 512)
		file.Read(buffer)
		mimeType := http.DetectContentType(buffer)
		file.Seek(0, 0)

		safeName := strings.ReplaceAll(fileHeader.Filename, " ", "_")
		filename := fmt.Sprintf("%d_%d_%s", userID, time.Now().UnixNano(), safeName)
		filePath := filepath.Join(s.uploadDir, filename)

		dst, err := os.Create(filePath)
		if err != nil {
			return uploadedCount, err
		}
		defer dst.Close()
		io.Copy(dst, file)

		dbPath := fmt.Sprintf("/uploads/photos/%s", filename)
		
		err = s.repo.SavePhoto(userID, albumID, fileHeader.Size, dbPath, city, lat, lng, mimeType)
		if err != nil {
			return uploadedCount, err
		}

		uploadedCount++
	}
	return uploadedCount, nil
}


func (s *PhotoService) GetUserPhotos(userID int) ([]map[string]interface{}, error) {
	return s.repo.GetPhotosByUserID(userID) 
}


func (s *PhotoService) GetAlbumPhotos(userID int, albumID int) ([]map[string]interface{}, error) {
	return s.repo.GetPhotosByAlbumID(userID, albumID) 
}


func (s *PhotoService) ClearUserPhotos(userID int) error {
	photos, err := s.repo.GetPhotosByUserID(userID)
	if err != nil {
		return err
	}

	for _, photo := range photos {
		path, ok := photo["url"].(string)
		if !ok {
			continue
		}

		fileName := filepath.Base(path)
		filePath := filepath.Join(s.uploadDir, fileName)

		if err := os.Remove(filePath); err != nil {
			log.Printf("[PhotoService] Could not delete file %s: %v", filePath, err)
		}
	}

	return s.repo.DeleteTemporaryPhotosByUserID(userID)
}


func (s *PhotoService) SaveAlbum(userID int, title, subtitle string) (int, error) {
	albumID, err := s.repo.CreateAlbum(userID, title, subtitle)
	if err != nil {
		return 0, fmt.Errorf("could not create album: %v", err)
	}

	err = s.repo.LinkPhotosToAlbum(userID, albumID)
	if err != nil {
		return 0, fmt.Errorf("could not link photos to album: %v", err)
	}

	return albumID, nil
}


func (s *PhotoService) GetUserAlbums(userID int) ([]repository.AlbumDTO, error) {
	return s.repo.GetUserAlbums(userID)
}


func (s *PhotoService) GetUserMarkers(userID int) ([]repository.MarkerDTO, error) {
	return s.repo.GetUserMarkers(userID)
}


func (s *PhotoService) GetAlbumsByLocation(userID int, lat, lng float64) ([]repository.AlbumDTO, error) {
	return s.repo.GetAlbumsByLocation(userID, lat, lng)
}



func (s *PhotoService) UpdateAlbum(userID int, albumID int, title, subtitle string) error {
	return s.repo.UpdateAlbum(userID, albumID, title, subtitle)
}

func (s *PhotoService) TogglePhotoFavorite(userID int, photoID int) (bool, error) {
	
	return s.repo.TogglePhotoFavorite(userID, photoID)
}

func (s *PhotoService) DeletePhoto(userID int, photoID int) error {
	
	dbPath, err := s.repo.GetPhotoByID(userID, photoID)
	if err != nil {
		return fmt.Errorf("photo not found: %v", err)
	}

	
	
	fileName := filepath.Base(dbPath)
	fullPath := filepath.Join(s.uploadDir, fileName)

	if err := os.Remove(fullPath); err != nil {
		
		
		log.Printf("[PhotoService] Warning: could not delete file %s: %v", fullPath, err)
	}

	
	return s.repo.DeletePhoto(userID, photoID)
}


func (s *PhotoService) GetComments(photoID int) ([]repository.CommentDTO, error) {
	
	comments, err := s.repo.GetCommentsByPhotoID(photoID)
	if err != nil {
		return nil, fmt.Errorf("could not fetch comments for photo %d: %v", photoID, err)
	}
	return comments, nil
}


func (s *PhotoService) AddComment(userID, photoID int, text string) (repository.CommentDTO, error) {
	if strings.TrimSpace(text) == "" {
		return repository.CommentDTO{}, fmt.Errorf("comment text cannot be empty")
	}
	return s.repo.AddComment(userID, photoID, text)
}

func (s *PhotoService) GetCollaborators(albumID int) ([]repository.CollaboratorDTO, error) {
	return s.repo.GetAlbumCollaborators(albumID)
}

func (s *PhotoService) AddCollaborator(albumID int, email string) error {
	
	
	return s.repo.AddCollaboratorByEmail(albumID, email)
}




func (s *PhotoService) GetPhotoPath(userID int, photoID int) (string, string, error) {
	
	dbPath, err := s.repo.GetPhotoPathByID(userID, photoID)
	if err != nil {
		return "", "", fmt.Errorf("photo not found: %v", err)
	}

	
	fileName := filepath.Base(dbPath)
	fullPath := filepath.Join(s.uploadDir, fileName)

	
	if _, err := os.Stat(fullPath); os.IsNotExist(err) {
		return "", "", fmt.Errorf("file not found on server")
	}

	return fullPath, fileName, nil
}
