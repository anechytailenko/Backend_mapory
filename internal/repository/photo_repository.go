package repository

import (
	"database/sql"
	"encoding/json"
	"time"
)

type PhotoRepository struct {
	db *sql.DB
}

func NewPhotoRepository(db *sql.DB) *PhotoRepository {
	return &PhotoRepository{db: db}
}

type MarkerDTO struct {
	ID         int     `json:"id"`
	Lat        float64 `json:"lat"`
	Lng        float64 `json:"lng"`
	AlbumID    int     `json:"albumId"`
	AlbumTitle string  `json:"albumTitle"`
	CityName   string  `json:"cityName"`
}

type AlbumDTO struct {
	ID         int                      `json:"id"`
	Title      string                   `json:"title"`
	Subtitle   string                   `json:"subtitle"`
	PhotoCount int                      `json:"photoCount"`
	Photos     []map[string]interface{} `json:"photos"`
	CreatedAt  time.Time                `json:"createdAt"`

	OwnerID     int    `json:"ownerId"`
	OwnerName   string `json:"ownerName"`
	OwnerEmail  string `json:"ownerEmail"`
	OwnerAvatar string `json:"ownerAvatar"`
}

func (r *PhotoRepository) GetUserAlbums(userID int) ([]AlbumDTO, error) {
	query := `
        SELECT 
            a.id, a.title, a.subtitle, a.created_at, 
            u.id as owner_id, u.name as owner_name, u.email as owner_email, COALESCE(u.avatar_url, '') as owner_avatar,
            COUNT(p.id) as photo_count,
            COALESCE(json_agg(json_build_object(
                'city', p.city_name,
                'sizeBytes', p.file_size_bytes,
                'type', p.mime_type,
                'latitude', p.latitude,
                'longitude', p.longitude,
                'isStarred', p.is_starred
            )) FILTER (WHERE p.id IS NOT NULL), '[]') as photos
        FROM albums a
        JOIN users u ON a.user_id = u.id
        LEFT JOIN photos p ON a.id = p.album_id
        LEFT JOIN album_collaborators ac ON a.id = ac.album_id
        WHERE a.user_id = $1 OR ac.user_id = $1
        GROUP BY a.id, u.id
        ORDER BY a.created_at DESC`

	rows, err := r.db.Query(query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var albums []AlbumDTO
	for rows.Next() {
		var a AlbumDTO
		var photosJSON []byte

		err := rows.Scan(
			&a.ID, &a.Title, &a.Subtitle, &a.CreatedAt,
			&a.OwnerID, &a.OwnerName, &a.OwnerEmail, &a.OwnerAvatar,
			&a.PhotoCount, &photosJSON,
		)
		if err != nil {
			return nil, err
		}
		if err := json.Unmarshal(photosJSON, &a.Photos); err != nil {
			return nil, err
		}
		albums = append(albums, a)
	}

	if albums == nil {
		albums = []AlbumDTO{}
	}
	return albums, nil
}

func (r *PhotoRepository) GetAlbumsByLocation(userID int, lat, lng float64) ([]AlbumDTO, error) {
	query := `
        SELECT 
            a.id, a.title, a.subtitle, a.created_at, 
            u.id as owner_id, u.name as owner_name, u.email as owner_email, COALESCE(u.avatar_url, '') as owner_avatar,
            COUNT(p2.id) as photo_count,
            COALESCE(json_agg(json_build_object(
                'city', p2.city_name,
                'sizeBytes', p2.file_size_bytes,
                'type', p2.mime_type,
                'latitude', p2.latitude,
                'longitude', p2.longitude,
                'isStarred', p2.is_starred
            )) FILTER (WHERE p2.id IS NOT NULL), '[]') as photos
        FROM albums a
        JOIN users u ON a.user_id = u.id
        JOIN photos p ON a.id = p.album_id
        LEFT JOIN photos p2 ON a.id = p2.album_id
        LEFT JOIN album_collaborators ac ON a.id = ac.album_id
        WHERE (a.user_id = $1 OR ac.user_id = $1)
          AND ABS(p.latitude - $2) < 0.0001 
          AND ABS(p.longitude - $3) < 0.0001
        GROUP BY a.id, u.id
        ORDER BY a.created_at DESC`

	rows, err := r.db.Query(query, userID, lat, lng)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var albums []AlbumDTO
	for rows.Next() {
		var a AlbumDTO
		var photosJSON []byte

		err := rows.Scan(
			&a.ID, &a.Title, &a.Subtitle, &a.CreatedAt,
			&a.OwnerID, &a.OwnerName, &a.OwnerEmail, &a.OwnerAvatar,
			&a.PhotoCount, &photosJSON,
		)
		if err != nil {
			return nil, err
		}
		if err := json.Unmarshal(photosJSON, &a.Photos); err != nil {
			return nil, err
		}
		albums = append(albums, a)
	}
	return albums, nil
}

func (r *PhotoRepository) UpdateAlbum(userID int, albumID int, title, subtitle string) error {
	query := `UPDATE albums SET title = $1, subtitle = $2 WHERE id = $3 AND user_id = $4`
	_, err := r.db.Exec(query, title, subtitle, albumID, userID)
	return err
}

func (r *PhotoRepository) SavePhoto(userID int, albumID *int, fileSize int64, path string, city string, lat float64, lng float64, mimeType string) error {
	query := `
        INSERT INTO photos (user_id, album_id, file_size_bytes, storage_path, city_name, latitude, longitude, mime_type) 
        VALUES ($1, $2, $3, $4, $5, $6, $7, $8)`
	_, err := r.db.Exec(query, userID, albumID, fileSize, path, city, lat, lng, mimeType)
	return err
}

func (r *PhotoRepository) GetPhotosByUserID(userID int) ([]map[string]interface{}, error) {
	query := `
        SELECT id, storage_path, city_name, created_at, file_size_bytes, mime_type, latitude, longitude, is_starred 
        FROM photos 
        WHERE user_id = $1 AND album_id IS NULL 
        ORDER BY created_at DESC`

	rows, err := r.db.Query(query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	return r.formatPhotoRows(rows)
}

func (r *PhotoRepository) GetPhotosByAlbumID(userID int, albumID int) ([]map[string]interface{}, error) {
	query := `
    SELECT DISTINCT p.id, p.storage_path, p.city_name, p.created_at, p.file_size_bytes, p.mime_type, p.latitude, p.longitude, p.is_starred 
    FROM photos p
    LEFT JOIN album_collaborators ac ON p.album_id = ac.album_id
    WHERE p.album_id = $2 
      AND (p.user_id = $1 OR ac.user_id = $1)
    ORDER BY p.created_at ASC`

	rows, err := r.db.Query(query, userID, albumID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	return r.formatPhotoRows(rows)
}

func (r *PhotoRepository) formatPhotoRows(rows *sql.Rows) ([]map[string]interface{}, error) {
	var photos []map[string]interface{}
	for rows.Next() {
		var id int
		var path, city, mimeType string
		var createdAt time.Time
		var size int64
		var lat, lng float64
		var isStarred bool

		if err := rows.Scan(&id, &path, &city, &createdAt, &size, &mimeType, &lat, &lng, &isStarred); err != nil {
			return nil, err
		}

		photos = append(photos, map[string]interface{}{
			"id":        id,
			"url":       "http://localhost:8080" + path,
			"city":      city,
			"createdAt": createdAt,
			"sizeBytes": size,
			"type":      mimeType,
			"latitude":  lat,
			"longitude": lng,
			"isStarred": isStarred,
		})
	}
	return photos, nil
}

func (r *PhotoRepository) DeleteTemporaryPhotosByUserID(userID int) error {
	query := `DELETE FROM photos WHERE user_id = $1 AND album_id IS NULL`
	_, err := r.db.Exec(query, userID)
	return err
}

func (r *PhotoRepository) CreateAlbum(userID int, title, subtitle string) (int, error) {
	var albumID int
	query := `INSERT INTO albums (user_id, title, subtitle) VALUES ($1, $2, $3) RETURNING id`
	err := r.db.QueryRow(query, userID, title, subtitle).Scan(&albumID)
	return albumID, err
}

func (r *PhotoRepository) LinkPhotosToAlbum(userID int, albumID int) error {
	query := `UPDATE photos SET album_id = $1 WHERE user_id = $2 AND album_id IS NULL`
	_, err := r.db.Exec(query, albumID, userID)
	return err
}

func (r *PhotoRepository) GetUserMarkers(userID int) ([]MarkerDTO, error) {
	query := `
        SELECT 
            MIN(p.id) as id, 
            p.latitude, 
            p.longitude, 
            COALESCE(p.album_id, 0) as album_id,
            COALESCE(a.title, 'Unsorted') as album_title,
            COALESCE(p.city_name, 'Unknown') as city_name
        FROM photos p
        LEFT JOIN albums a ON p.album_id = a.id
        LEFT JOIN album_collaborators ac ON p.album_id = ac.album_id
        WHERE (p.user_id = $1 OR ac.user_id = $1)
          AND p.latitude IS NOT NULL 
          AND p.longitude IS NOT NULL
        GROUP BY p.latitude, p.longitude, p.album_id, a.title, p.city_name`

	rows, err := r.db.Query(query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	markers := []MarkerDTO{}
	for rows.Next() {
		var m MarkerDTO
		if err := rows.Scan(&m.ID, &m.Lat, &m.Lng, &m.AlbumID, &m.AlbumTitle, &m.CityName); err != nil {
			return nil, err
		}
		markers = append(markers, m)
	}

	if markers == nil {
		markers = []MarkerDTO{}
	}
	return markers, nil
}

func (r *PhotoRepository) TogglePhotoFavorite(userID int, photoID int) (bool, error) {
	var newState bool
	query := `
        UPDATE photos 
        SET is_starred = NOT is_starred 
        WHERE id = $1 AND (
            user_id = $2 OR 
            exists (
                SELECT 1 FROM album_collaborators ac 
                WHERE ac.album_id = photos.album_id AND ac.user_id = $2
            )
        )
        RETURNING is_starred`

	err := r.db.QueryRow(query, photoID, userID).Scan(&newState)
	return newState, err
}

func (r *PhotoRepository) GetPhotoByID(userID int, photoID int) (string, error) {
	var path string
	query := `SELECT storage_path FROM photos WHERE id = $1 AND user_id = $2`
	err := r.db.QueryRow(query, photoID, userID).Scan(&path)
	return path, err
}

func (r *PhotoRepository) DeletePhoto(userID int, photoID int) error {
	query := `DELETE FROM photos WHERE id = $1 AND user_id = $2`
	_, err := r.db.Exec(query, photoID, userID)
	return err
}

type CommentDTO struct {
	ID         int       `json:"id"`
	AuthorName string    `json:"authorName"`
	AvatarSrc  string    `json:"avatarSrc"`
	Text       string    `json:"text"`
	CreatedAt  time.Time `json:"createdAt"`
}

func (r *PhotoRepository) GetCommentsByPhotoID(photoID int) ([]CommentDTO, error) {

	query := `
        SELECT 
            c.id, 
            u.name AS author_name, 
            COALESCE(u.avatar_url, '') AS avatar_src, 
            c.text, 
            c.created_at
        FROM comments c
        JOIN users u ON c.user_id = u.id
        WHERE c.photo_id = $1
        ORDER BY c.created_at DESC`

	rows, err := r.db.Query(query, photoID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	comments := []CommentDTO{}

	for rows.Next() {
		var c CommentDTO

		if err := rows.Scan(&c.ID, &c.AuthorName, &c.AvatarSrc, &c.Text, &c.CreatedAt); err != nil {
			return nil, err
		}
		comments = append(comments, c)
	}

	return comments, nil
}

func (r *PhotoRepository) AddComment(userID, photoID int, text string) (CommentDTO, error) {
	var c CommentDTO

	query := `
        WITH inserted_comment AS (
            INSERT INTO comments (user_id, photo_id, text) 
            VALUES ($1, $2, $3) 
            RETURNING id, user_id, text, created_at
        )
        SELECT 
            ic.id, u.name, COALESCE(u.avatar_url, ''), ic.text, ic.created_at
        FROM inserted_comment ic
        JOIN users u ON ic.user_id = u.id`

	err := r.db.QueryRow(query, userID, photoID, text).Scan(
		&c.ID, &c.AuthorName, &c.AvatarSrc, &c.Text, &c.CreatedAt,
	)

	return c, err
}

type CollaboratorDTO struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	Email     string `json:"email"`
	AvatarURL string `json:"avatarUrl"`
}

func (r *PhotoRepository) GetAlbumCollaborators(albumID int) ([]CollaboratorDTO, error) {
	query := `
        SELECT CAST(u.id AS TEXT), u.name, u.email, COALESCE(u.avatar_url, '')
        FROM users u
        JOIN album_collaborators ac ON u.id = ac.user_id
        WHERE ac.album_id = $1
        ORDER BY ac.added_at ASC`

	rows, err := r.db.Query(query, albumID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	collaborators := []CollaboratorDTO{}
	for rows.Next() {
		var c CollaboratorDTO
		if err := rows.Scan(&c.ID, &c.Name, &c.Email, &c.AvatarURL); err != nil {
			return nil, err
		}
		collaborators = append(collaborators, c)
	}
	return collaborators, nil
}

func (r *PhotoRepository) AddCollaboratorByEmail(albumID int, email string) error {
	query := `
        INSERT INTO album_collaborators (album_id, user_id)
        SELECT $1, id FROM users WHERE email = $2
        ON CONFLICT DO NOTHING`
	_, err := r.db.Exec(query, albumID, email)
	return err
}

func (r *PhotoRepository) GetPhotoPathByID(userID int, photoID int) (string, error) {
	var path string
	query := `
        SELECT p.storage_path 
        FROM photos p
        LEFT JOIN album_collaborators ac ON p.album_id = ac.album_id
        WHERE p.id = $1 AND (p.user_id = $2 OR ac.user_id = $2)`

	err := r.db.QueryRow(query, photoID, userID).Scan(&path)
	if err != nil {
		return "", err
	}
	return path, nil
}
