package handlers

import (
    "encoding/json"
    "net/http"

    "belajar-go/config"
    "belajar-go/models"
)

func GetTransaksi(w http.ResponseWriter, r *http.Request) {
    query := `
        SELECT t.id, t.barang_id, b.nama, t.jumlah, t.total_harga
        FROM transaksi t
        JOIN barang b ON t.barang_id = b.id
        ORDER BY t.id
    `
    rows, err := config.DB.Query(query)
    if err != nil {
        http.Error(w, err.Error(), http.StatusInternalServerError)
        return
    }
    defer rows.Close()

    var list []models.Transaksi
    for rows.Next() {
        var t models.Transaksi
        if err := rows.Scan(&t.ID, &t.BarangID, &t.NamaBarang, &t.Jumlah, &t.TotalHarga); err != nil {
            http.Error(w, err.Error(), http.StatusInternalServerError)
            return
        }
        list = append(list, t)
    }

    w.Header().Set("Content-Type", "application/json")
    json.NewEncoder(w).Encode(list)
}

func CreateTransaksi(w http.ResponseWriter, r *http.Request) {
    var req models.TransaksiRequest
    if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
        http.Error(w, "Input JSON tidak valid", http.StatusBadRequest)
        return
    }

    tx, err := config.DB.Begin()
    if err != nil {
        http.Error(w, err.Error(), http.StatusInternalServerError)
        return
    }
    defer tx.Rollback()

    var harga, stok int
    err = tx.QueryRow("SELECT harga, stok FROM barang WHERE id = $1", req.BarangID).Scan(&harga, &stok)
    if err != nil {
        http.Error(w, "Barang tidak ditemukan", http.StatusNotFound)
        return
    }

    if stok < req.Jumlah {
        http.Error(w, "Stok tidak mencukupi", http.StatusBadRequest)
        return
    }

    _, err = tx.Exec("UPDATE barang SET stok = stok - $1 WHERE id = $2", req.Jumlah, req.BarangID)
    if err != nil {
        http.Error(w, err.Error(), http.StatusInternalServerError)
        return
    }

    totalHarga := harga * req.Jumlah
    var t models.Transaksi
    err = tx.QueryRow(
        "INSERT INTO transaksi (barang_id, jumlah, total_harga) VALUES ($1, $2, $3) RETURNING id, barang_id, jumlah, total_harga",
        req.BarangID, req.Jumlah, totalHarga,
    ).Scan(&t.ID, &t.BarangID, &t.Jumlah, &t.TotalHarga)
    if err != nil {
        http.Error(w, err.Error(), http.StatusInternalServerError)
        return
    }

    if err := tx.Commit(); err != nil {
        http.Error(w, err.Error(), http.StatusInternalServerError)
        return
    }

    w.Header().Set("Content-Type", "application/json")
    w.WriteHeader(http.StatusCreated)
    json.NewEncoder(w).Encode(t)
}
