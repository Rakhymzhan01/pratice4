package handlers

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"strconv"
	"strings"

	"movie-api/internal/models"

	"github.com/gorilla/mux"
)

func GetMovies(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		rows, err := db.Query("SELECT id, title, year, rating, genre, director, actors, description FROM movies")
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		defer rows.Close()

		var movies []models.Movie
		for rows.Next() {
			var movie models.Movie
			if err := movie.Scan(rows); err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}
			movies = append(movies, movie)
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(movies)
	}
}

func GetMovie(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		vars := mux.Vars(r)
		id, err := strconv.Atoi(vars["id"])
		if err != nil {
			http.Error(w, "Invalid ID", http.StatusBadRequest)
			return
		}

		var movie models.Movie
		row := db.QueryRow("SELECT id, title, year, rating, genre, director, actors, description FROM movies WHERE id = $1", id)

		var actorsJSON []byte
		err = row.Scan(&movie.ID, &movie.Title, &movie.Year, &movie.Rating, &movie.Genre, &movie.Director, &actorsJSON, &movie.Description)
		if err == sql.ErrNoRows {
			http.Error(w, "Movie not found", http.StatusNotFound)
			return
		} else if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		if err := json.Unmarshal(actorsJSON, &movie.Actors); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(movie)
	}
}

func CreateMovie(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var movie models.Movie
		if err := json.NewDecoder(r.Body).Decode(&movie); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}

		actorsJSON, err := json.Marshal(movie.Actors)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		var id int
		err = db.QueryRow(
			"INSERT INTO movies (title, year, rating, genre, director, actors, description) VALUES ($1, $2, $3, $4, $5, $6, $7) RETURNING id",
			movie.Title, movie.Year, movie.Rating, movie.Genre, movie.Director, actorsJSON, movie.Description,
		).Scan(&id)

		if err != nil {
			if strings.Contains(err.Error(), "duplicate key") {
				http.Error(w, "Movie with this title already exists", http.StatusConflict)
				return
			}
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		movie.ID = id
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		json.NewEncoder(w).Encode(movie)
	}
}

func UpdateMovie(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		vars := mux.Vars(r)
		id, err := strconv.Atoi(vars["id"])
		if err != nil {
			http.Error(w, "Invalid ID", http.StatusBadRequest)
			return
		}

		var movie models.Movie
		if err := json.NewDecoder(r.Body).Decode(&movie); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}

		actorsJSON, err := json.Marshal(movie.Actors)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		result, err := db.Exec(
			"UPDATE movies SET title=$1, year=$2, rating=$3, genre=$4, director=$5, actors=$6, description=$7 WHERE id=$8",
			movie.Title, movie.Year, movie.Rating, movie.Genre, movie.Director, actorsJSON, movie.Description, id,
		)

		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		rowsAffected, _ := result.RowsAffected()
		if rowsAffected == 0 {
			http.Error(w, "Movie not found", http.StatusNotFound)
			return
		}

		movie.ID = id
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(movie)
	}
}

func DeleteMovie(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		vars := mux.Vars(r)
		id, err := strconv.Atoi(vars["id"])
		if err != nil {
			http.Error(w, "Invalid ID", http.StatusBadRequest)
			return
		}

		result, err := db.Exec("DELETE FROM movies WHERE id = $1", id)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		rowsAffected, _ := result.RowsAffected()
		if rowsAffected == 0 {
			http.Error(w, "Movie not found", http.StatusNotFound)
			return
		}

		w.WriteHeader(http.StatusNoContent)
	}
}
