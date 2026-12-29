// Student-created categories, and their removal by moderators.
package handler

import (
	"log"
	"net/http"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/HSley13/ndhu-student-hub/internal/middleware"
	"github.com/HSley13/ndhu-student-hub/internal/model"
	"github.com/go-chi/chi/v5"
)

const (
	maxCategoryName        = 40
	maxCategoryDescription = 300
	categoriesPerDay       = 3 // per student, to keep the list from filling with spam
)

// CreateCategory adds a category. Either name may be omitted, in which case
// the other is used for both languages.
// POST /api/v1/categories
// Body: {"name_en": "Basketball", "name_zh": "籃球", "description": "..."}
func (h *PostHandler) CreateCategory(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r.Context())

	var req struct {
		NameEN      string `json:"name_en"`
		NameZH      string `json:"name_zh"`
		Description string `json:"description"`
	}
	if !decodeJSON(w, r, &req) {
		return
	}
	nameEN, nameZH := strings.TrimSpace(req.NameEN), strings.TrimSpace(req.NameZH)
	if nameEN == "" {
		nameEN = nameZH
	}
	if nameZH == "" {
		nameZH = nameEN
	}
	if nameEN == "" {
		respondError(w, http.StatusBadRequest, "a category name is required")
		return
	}
	if utf8.RuneCountInString(nameEN) > maxCategoryName || utf8.RuneCountInString(nameZH) > maxCategoryName {
		respondError(w, http.StatusBadRequest, "category names must be at most 40 characters")
		return
	}
	var description *string
	if d := strings.TrimSpace(req.Description); d != "" {
		if utf8.RuneCountInString(d) > maxCategoryDescription {
			respondError(w, http.StatusBadRequest, "description must be at most 300 characters")
			return
		}
		description = &d
	}

	var recent int
	if err := h.DB.QueryRow(r.Context(),
		`SELECT COUNT(*) FROM category
		 WHERE created_by = $1 AND created_at > NOW() - INTERVAL '1 day'`, userID).Scan(&recent); err != nil {
		log.Printf("ERROR counting categories: %v", err)
		respondError(w, http.StatusInternalServerError, "failed to create category")
		return
	}
	if recent >= categoriesPerDay {
		respondError(w, http.StatusTooManyRequests, "you can create at most 3 categories a day")
		return
	}

	// The same description is shown in both languages
	var c model.Category
	err := h.DB.QueryRow(r.Context(),
		`INSERT INTO category (name_en, name_zh, description_en, description_zh, created_by)
		 VALUES ($1, $2, $3, $3, $4)
		 RETURNING category_id, name_en, name_zh, description_en, description_zh, icon`,
		nameEN, nameZH, description, userID,
	).Scan(&c.CategoryID, &c.NameEN, &c.NameZH, &c.DescriptionEN, &c.DescriptionZH, &c.Icon)
	if isUniqueViolation(err) {
		respondError(w, http.StatusConflict, "a category with this name already exists")
		return
	}
	if err != nil {
		log.Printf("ERROR creating category: %v", err)
		respondError(w, http.StatusInternalServerError, "failed to create category")
		return
	}

	respondJSON(w, http.StatusCreated, c)
}

// DeleteCategory removes a category (moderators only). If it still has
// posts, move_to must name the category they move to; moving and deleting
// happen in one transaction.
// DELETE /api/v1/categories/{id}?move_to=3
func (h *PostHandler) DeleteCategory(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(chi.URLParam(r, "id"))
	if err != nil {
		respondError(w, http.StatusBadRequest, "invalid category ID")
		return
	}
	var moveTo *int
	if v := r.URL.Query().Get("move_to"); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil || n == id {
			respondError(w, http.StatusBadRequest, "move_to must be another category's ID")
			return
		}
		moveTo = &n
	}

	ctx := r.Context()
	tx, err := h.DB.Begin(ctx)
	if err != nil {
		log.Printf("ERROR starting category delete: %v", err)
		respondError(w, http.StatusInternalServerError, "failed to delete category")
		return
	}
	defer tx.Rollback(ctx) // no-op after Commit

	var moved int64
	if moveTo != nil {
		tag, err := tx.Exec(ctx, `UPDATE post SET category_id = $1 WHERE category_id = $2`, *moveTo, id)
		if isForeignKeyViolation(err) {
			respondError(w, http.StatusBadRequest, "move_to category not found")
			return
		}
		if err != nil {
			log.Printf("ERROR moving posts: %v", err)
			respondError(w, http.StatusInternalServerError, "failed to delete category")
			return
		}
		moved = tag.RowsAffected()
	}

	// post.category_id is ON DELETE RESTRICT, so posts left behind
	// (including soft-deleted ones) make this fail rather than vanish
	tag, err := tx.Exec(ctx, `DELETE FROM category WHERE category_id = $1`, id)
	if isForeignKeyViolation(err) {
		respondError(w, http.StatusConflict, "this category still has posts; choose a category to move them to")
		return
	}
	if err != nil {
		log.Printf("ERROR deleting category: %v", err)
		respondError(w, http.StatusInternalServerError, "failed to delete category")
		return
	}
	if tag.RowsAffected() == 0 {
		respondError(w, http.StatusNotFound, "category not found")
		return
	}

	if err := tx.Commit(ctx); err != nil {
		log.Printf("ERROR committing category delete: %v", err)
		respondError(w, http.StatusInternalServerError, "failed to delete category")
		return
	}
	respondJSON(w, http.StatusOK, map[string]interface{}{"moved_posts": moved})
}
