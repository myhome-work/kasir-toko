package handlers

import (
    "encoding/json"
    "net/http"
    "strconv"

    "belajar-go/config"
    "belajar-go/models"
)

func GetBarang(w http.ResponseWriter, r *http.Request) {
    rows, err := config.DB.Query("SELECT id, nama, harga, stok FROM barang ORDER BY id")
    if err != nil {
        http.Error(w, err.Error(), http.StatusInternalServerError)
        return
    }
    defer rows.Close()

    var list []models.Barang
    for rows.Next() {
        var b models.Barang
        if err := rows.Scan(&b.ID, &b.Nama, &b.Harga, &b.Stok); err != nil {
            http.Error(w, err.Error(), http.StatusInternalServerError)
            return
        }
        list = append(list, b)
    }

    w.Header().Set("Content-Type", "application/json")
    json.NewEncoder(w).Encode(list)
}

func CreateBarang(w http.ResponseWriter, r *http.Request) {
    var b models.Barang
    if err := json.NewDecoder(r.Body).Decode(&b); err != nil {
        http.Error(w, "Input JSON tidak valid", http.StatusBadRequest)
        return
    }

    err := config.DB.QueryRow(
        "INSERT INTO barang (nama, harga, stok) VALUES ($1, $2, $3) RETURNING id",
        b.Nama, b.Harga, b.Stok,
    ).Scan(&b.ID)
    if err != nil {
        http.Error(w, err.Error(), http.StatusInternalServerError)
        return
    }

    w.Header().Set("Content-Type", "application/json")
    w.WriteHeader(http.StatusCreated)
    json.NewEncoder(w).Encode(b)
}

func UpdateBarang(w http.ResponseWriter, r *http.Request) {
    id, err := strconv.Atoi(r.URL.Query().Get("id"))
    if err != nil {
        http.Error(w, "ID tidak valid", http.StatusBadRequest)
        return
    }

    var b models.Barang
    if err := json.NewDecoder(r.Body).Decode(&b); err != nil {
        http.Error(w, "Input JSON tidak valid", http.StatusBadRequest)
        return
    }

    res, err := config.DB.Exec(
        "UPDATE barang SET nama = $1, harga = $2, stok = $3 WHERE id = $4",
        b.Nama, b.Harga, b.Stok, id,
    )
    if err != nil {
        http.Error(w, err.Error(), http.StatusInternalServerError)
        return
    }
    rows, _ := res.RowsAffected()
    if rows == 0 {
        http.Error(w, "Barang tidak ditemukan", http.StatusNotFound)
        return
    }

    b.ID = id
    w.Header().Set("Content-Type", "application/json")
    json.NewEncoder(w).Encode(b)
}

func DeleteBarang(w http.ResponseWriter, r *http.Request) {
    id, err := strconv.Atoi(r.URL.Query().Get("id"))
    if err != nil {
        http.Error(w, "ID tidak valid", http.StatusBadRequest)
        return
    }

    res, err := config.DB.Exec("DELETE FROM barang WHERE id = $1", id)
    if err != nil {
        http.Error(w, "Gagal menghapus (pastikan barang tidak dipakai di transaksi)", http.StatusConflict)
        return
    }
    rows, _ := res.RowsAffected()
    if rows == 0 {
        http.Error(w, "Barang tidak ditemukan", http.StatusNotFound)
        return
    }

    w.Header().Set("Content-Type", "application/json")
    json.NewEncoder(w).Encode(map[string]string{"pesan": "Barang berhasil dihapus"})
}
