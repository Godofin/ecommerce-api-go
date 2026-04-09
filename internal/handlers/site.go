package handlers

import (
	"encoding/json"
	"github.com/Godofin/ecommerce-api-go/internal/database"
	"github.com/Godofin/ecommerce-api-go/internal/models"
	"net/http"
)

func GetSiteConfig(w http.ResponseWriter, r *http.Request) {
	rows, err := database.DB.Query("SELECT id, key, value, type, updated_at FROM site_configs")
	if err != nil {
		http.Error(w, "Erro ao listar configurações", http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var configs []models.SiteConfig
	for rows.Next() {
		var c models.SiteConfig
		rows.Scan(&c.ID, &c.Key, &c.Value, &c.Type, &c.UpdatedAt)
		configs = append(configs, c)
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(configs)
}

func UpdateSiteConfig(w http.ResponseWriter, r *http.Request) {
	var c models.SiteConfig
	if err := json.NewDecoder(r.Body).Decode(&c); err != nil {
		http.Error(w, "JSON inválido", http.StatusBadRequest)
		return
	}

	_, err := database.DB.Exec("INSERT OR REPLACE INTO site_configs (key, value, type) VALUES (?, ?, ?)",
		c.Key, c.Value, c.Type)
	if err != nil {
		http.Error(w, "Erro ao atualizar configuração", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(c)
}
