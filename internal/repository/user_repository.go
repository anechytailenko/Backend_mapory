package repository

import "database/sql"

type UserRepository struct {
	db *sql.DB
}

func NewUserRepository(db *sql.DB) *UserRepository {
	return &UserRepository{db: db}
}


func (r *UserRepository) CreateUser(name, email, passwordHash string) error {
	query := "INSERT INTO users (name, email, password_hash) VALUES ($1, $2, $3)"
	_, err := r.db.Exec(query, name, email, passwordHash)
	return err
}

func (r *UserRepository) GetUserByEmail(email string) (int, string, string, error) {
	var id int
	var name string
	var hash string
	err := r.db.QueryRow("SELECT id, name, password_hash FROM users WHERE email = $1", email).Scan(&id, &name, &hash)
	return id, name, hash, err
}

func (r *UserRepository) EmailExists(email string) (bool, error) {
	var exists bool
	err := r.db.QueryRow("SELECT EXISTS(SELECT 1 FROM users WHERE email = $1)", email).Scan(&exists)
	return exists, err
}

func (r *UserRepository) GetSidebarData(userID int) (name, role, avatar string, limit int64, used int64, err error) {
	query := `
        SELECT 
            u.name, 
            COALESCE(u.role, 'Pro Member') as role, 
            COALESCE(u.avatar_url, '') as avatar_url, 
            u.storage_limit_bytes,
            COALESCE(SUM(p.file_size_bytes), 0) as used_bytes
        FROM users u
        LEFT JOIN photos p ON u.id = p.user_id
        WHERE u.id = $1
        GROUP BY u.id`

	err = r.db.QueryRow(query, userID).Scan(&name, &role, &avatar, &limit, &used)
	return
}


func (r *UserRepository) GetAllUsers(excludeID int) ([]CollaboratorDTO, error) {
	query := `
        SELECT CAST(id AS TEXT), name, email, COALESCE(avatar_url, '')
        FROM users
        WHERE id != $1
        ORDER BY name ASC`

	rows, err := r.db.Query(query, excludeID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var users []CollaboratorDTO = []CollaboratorDTO{}
	for rows.Next() {
		var u CollaboratorDTO
		if err := rows.Scan(&u.ID, &u.Name, &u.Email, &u.AvatarURL); err != nil {
			return nil, err
		}
		users = append(users, u)
	}
	return users, nil
}
