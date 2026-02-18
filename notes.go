package main

import (
	"time"
)

// Notebook represents a single notebook
type Notebook struct {
	ID        int64     `json:"id"`
	Title     string    `json:"title"`
	Color     string    `json:"color"`
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}

// Note represents a single note
type Note struct {
	ID         int64     `json:"id"`
	NotebookID int64     `json:"notebookId"`
	Title      string    `json:"title"`
	Content    string    `json:"content"`
	Category   string    `json:"category"`
	CreatedAt  time.Time `json:"createdAt"`
	UpdatedAt  time.Time `json:"updatedAt"`
}

// CreateNotebook creates a new notebook
func (a *App) CreateNotebook(title string, color string) (Notebook, error) {
	stmt, err := db.Prepare("INSERT INTO notebooks (title, color) VALUES (?, ?)")
	if err != nil {
		return Notebook{}, err
	}
	defer stmt.Close()

	res, err := stmt.Exec(title, color)
	if err != nil {
		return Notebook{}, err
	}

	id, err := res.LastInsertId()
	if err != nil {
		return Notebook{}, err
	}

	return a.GetNotebook(id)
}

// GetNotebook returns a single notebook by ID
func (a *App) GetNotebook(id int64) (Notebook, error) {
	var notebook Notebook
	err := db.QueryRow("SELECT id, title, color, created_at, updated_at FROM notebooks WHERE id = ?", id).Scan(&notebook.ID, &notebook.Title, &notebook.Color, &notebook.CreatedAt, &notebook.UpdatedAt)
	if err != nil {
		return Notebook{}, err
	}
	return notebook, nil
}

// GetNotebooks returns all notebooks
func (a *App) GetNotebooks() ([]Notebook, error) {
	rows, err := db.Query("SELECT id, title, color, created_at, updated_at FROM notebooks ORDER BY updated_at DESC")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var notebooks []Notebook
	for rows.Next() {
		var notebook Notebook
		err := rows.Scan(&notebook.ID, &notebook.Title, &notebook.Color, &notebook.CreatedAt, &notebook.UpdatedAt)
		if err != nil {
			return nil, err
		}
		notebooks = append(notebooks, notebook)
	}

	return notebooks, nil
}

// UpdateNotebook updates an existing notebook
func (a *App) UpdateNotebook(id int64, title string, color string) (Notebook, error) {
	stmt, err := db.Prepare("UPDATE notebooks SET title = ?, color = ?, updated_at = CURRENT_TIMESTAMP WHERE id = ?")
	if err != nil {
		return Notebook{}, err
	}
	defer stmt.Close()

	_, err = stmt.Exec(title, color, id)
	if err != nil {
		return Notebook{}, err
	}

	return a.GetNotebook(id)
}

// DeleteNotebook deletes a notebook by ID
func (a *App) DeleteNotebook(id int64) error {
	stmt, err := db.Prepare("DELETE FROM notebooks WHERE id = ?")
	if err != nil {
		return err
	}
	defer stmt.Close()

	_, err = stmt.Exec(id)
	return err
}

// CreateNote creates a new note
func (a *App) CreateNote(notebookID int64, title, content, category string) (Note, error) {
	stmt, err := db.Prepare("INSERT INTO notes (notebook_id, title, content, category) VALUES (?, ?, ?, ?)")
	if err != nil {
		return Note{}, err
	}
	defer stmt.Close()

	res, err := stmt.Exec(notebookID, title, content, category)
	if err != nil {
		return Note{}, err
	}

	id, err := res.LastInsertId()
	if err != nil {
		return Note{}, err
	}

	return a.GetNote(id)
}

// GetNote returns a single note by ID
func (a *App) GetNote(id int64) (Note, error) {
	var note Note
	err := db.QueryRow("SELECT id, notebook_id, title, content, category, created_at, updated_at FROM notes WHERE id = ?", id).Scan(&note.ID, &note.NotebookID, &note.Title, &note.Content, &note.Category, &note.CreatedAt, &note.UpdatedAt)
	if err != nil {
		return Note{}, err
	}
	return note, nil
}

// GetNotesForNotebook returns all notes for a given notebook
func (a *App) GetNotesForNotebook(notebookID int64) ([]Note, error) {
	rows, err := db.Query("SELECT id, notebook_id, title, content, category, created_at, updated_at FROM notes WHERE notebook_id = ? ORDER BY updated_at DESC", notebookID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var notes []Note
	for rows.Next() {
		var note Note
		err := rows.Scan(&note.ID, &note.NotebookID, &note.Title, &note.Content, &note.Category, &note.CreatedAt, &note.UpdatedAt)
		if err != nil {
			return nil, err
		}
		notes = append(notes, note)
	}

	return notes, nil
}

// UpdateNote updates an existing note
func (a *App) UpdateNote(id int64, title, content, category string) (Note, error) {
	stmt, err := db.Prepare("UPDATE notes SET title = ?, content = ?, category = ?, updated_at = CURRENT_TIMESTAMP WHERE id = ?")
	if err != nil {
		return Note{}, err
	}
	defer stmt.Close()

	_, err = stmt.Exec(title, content, category, id)
	if err != nil {
		return Note{}, err
	}

	return a.GetNote(id)
}

// DeleteNote deletes a note by ID
func (a *App) DeleteNote(id int64) error {
	stmt, err := db.Prepare("DELETE FROM notes WHERE id = ?")
	if err != nil {
		return err
	}
	defer stmt.Close()

	_, err = stmt.Exec(id)
	return err
}
