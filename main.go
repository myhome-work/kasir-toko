package main

import (
    "log"
    "net/http"

    "belajar-go/config"
    "belajar-go/handlers"
)

func main() {
    config.ConnectDB()

    http.HandleFunc("/barang", func(w http.ResponseWriter, r *http.Request) {
        switch r.Method {
        case http.MethodGet:
            handlers.GetBarang(w, r)
        case http.MethodPost:
            handlers.CreateBarang(w, r)
        case http.MethodPut:
            handlers.UpdateBarang(w, r)
        case http.MethodDelete:
            handlers.DeleteBarang(w, r)
        default:
            http.Error(w, "Method tidak diizinkan", http.StatusMethodNotAllowed)
        }
    })

    http.HandleFunc("/transaksi", func(w http.ResponseWriter, r *http.Request) {
        switch r.Method {
        case http.MethodGet:
            handlers.GetTransaksi(w, r)
        case http.MethodPost:
            handlers.CreateTransaksi(w, r)
        default:
            http.Error(w, "Method tidak diizinkan", http.StatusMethodNotAllowed)
        }
    })

    log.Println("Server berjalan di port :8080...")
    log.Fatal(http.ListenAndServe(":8080", nil))
}
