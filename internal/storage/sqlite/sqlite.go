package sqlite

import (
	"database/sql"
	"fmt"

	"github.com/itshirdeshk/students-api/internal/config"
	"github.com/itshirdeshk/students-api/internal/types"
	_ "modernc.org/sqlite"
)

type SQLite struct {
	DB *sql.DB
}

func New(cfg *config.Config) (*SQLite, error) {
	db, err := sql.Open("sqlite", cfg.StoragePath)
	if err != nil {
		return nil, err
	}

	_, err = db.Exec(`
	CREATE TABLE IF NOT EXISTS students (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		name TEXT NOT NULL,
		email TEXT NOT NULL UNIQUE,
		age INTEGER NOT NULL
	)`)

	if err != nil {
		return nil, err
	}

	return &SQLite{DB: db}, nil
}

func (s *SQLite) CreateStudent(name string, email string, age int) (int64, error) {

	stmt, err := s.DB.Prepare(
		"INSERT INTO STUDENTS (name, email, age) VALUES (?, ?, ?)",
	)
	if err != nil {
		return 0, err
	}

	defer stmt.Close()

	result, err := stmt.Exec(name, email, age)
	if err != nil {
		return 0, err
	}

	lastId, err := result.LastInsertId()
	if err != nil {
		return 0, err
	}

	return lastId, nil
}

func (s *SQLite) GetStudentByID(id int64) (types.Student, error) {
	stmt, err := s.DB.Prepare("SELECT id, name, email, age FROM students where id = ? LIMIT 1")

	if err != nil {
		return types.Student{}, err
	}

	defer stmt.Close()

	var student types.Student

	err = stmt.QueryRow(id).Scan(&student.Id, &student.Name, &student.Email, &student.Age)

	if err != nil {
		if err == sql.ErrNoRows {
			return types.Student{}, fmt.Errorf("no student found with id %s", fmt.Sprint(id))
		}

		return types.Student{}, fmt.Errorf("query error: %s", err)
	}
	return student, nil
}

func (s *SQLite) GetAllStudents() ([]types.Student, error) {
	stmt, err := s.DB.Prepare("SELECT id, name, email, age FROM students")
	if err != nil {
		return []types.Student{}, err
	}

	defer stmt.Close()

	rows, err := stmt.Query()
	if err != nil {
		return []types.Student{}, err
	}

	defer rows.Close()

	var students []types.Student

	for rows.Next() {
		var s types.Student

		err := rows.Scan(&s.Id, &s.Name, &s.Email, &s.Age)

		if err != nil {
			return nil, err
		}

		students = append(students, s)
	}

	// always check this
	if err := rows.Err(); err != nil {
		return nil, err
	}

	return students, nil
}
