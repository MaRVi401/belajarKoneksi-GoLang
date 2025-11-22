package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strconv"

	"github.com/go-sql-driver/mysql"
	"github.com/gorilla/mux"
)

// 1. Struktur Data (Model)
type Pegawai struct {
	ID      int    `json:"id"`
	Nama    string `json:"nama"`
	Jabatan string `json:"jabatan"`
	Email   string `json:"email"`
}

// 2. Koneksi Database (Global)
var db *sql.DB

// 3. Konfigurasi Koneksi (UNTUK MySQL)
const (
	dbUser = "root"
	dbPass = ""
	dbHost = "localhost"
	dbPort = "3306"
	dbName = "learn-golang"
)

func init() {
	// String koneksi MySQL
	cfg := mysql.Config{
		User:      dbUser,
		Passwd:    dbPass,
		Net:       "tcp",
		Addr:      fmt.Sprintf("%s:%s", dbHost, dbPort),
		DBName:    dbName,
		ParseTime: true,
	}

	var err error
	// Menggunakan "mysql" sebagai driver name
	db, err = sql.Open("mysql", cfg.FormatDSN())
	if err != nil {
		log.Fatal("Gagal membuka koneksi:", err)
	}

	err = db.Ping()
	if err != nil {
		log.Fatal("Koneksi database gagal:", err)
	}
	fmt.Println("Koneksi ke MySQL berhasil!")
}

// --- HANDLER (CRUD LENGKAP) ---

// 4. Handler: Create New Pegawai (CREATE)
func createPegawai(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	var p Pegawai
	if err := json.NewDecoder(r.Body).Decode(&p); err != nil {
		http.Error(w, "Gagal memproses request body", http.StatusBadRequest)
		return
	}

	// MySQL TIDAK memerlukan kutip ganda
	sqlStatement := `INSERT INTO pegawai (nama, jabatan, email) VALUES (?, ?, ?)`
	result, err := db.Exec(sqlStatement, p.Nama, p.Jabatan, p.Email)

	if err != nil {
		http.Error(w, "Gagal menyimpan data pegawai: "+err.Error(), http.StatusInternalServerError)
		return
	}

	lastInsertID, _ := result.LastInsertId()
	p.ID = int(lastInsertID)

	json.NewEncoder(w).Encode(map[string]interface{}{
		"message": "Data pegawai berhasil ditambahkan!",
		"data":    p,
	})
}

// 5. Handler: Get All Pegawai (READ ALL)
func getPegawai(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	rows, err := db.Query(`SELECT id, nama, jabatan, email FROM pegawai ORDER BY id ASC`)
	if err != nil {
		http.Error(w, "Gagal mengambil data: "+err.Error(), http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var pegawais []Pegawai
	for rows.Next() {
		var p Pegawai
		if err := rows.Scan(&p.ID, &p.Nama, &p.Jabatan, &p.Email); err != nil {
			log.Println(err)
			continue
		}
		pegawais = append(pegawais, p)
	}
	json.NewEncoder(w).Encode(pegawais)
}

// 6. Handler: Get Pegawai By ID (READ ONE)
func getPegawaiByID(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	params := mux.Vars(r)
	id := params["id"]

	sqlStatement := `SELECT id, nama, jabatan, email FROM pegawai WHERE id=?`
	var p Pegawai

	err := db.QueryRow(sqlStatement, id).Scan(&p.ID, &p.Nama, &p.Jabatan, &p.Email)

	if err == sql.ErrNoRows {
		http.Error(w, fmt.Sprintf("Pegawai dengan ID %s tidak ditemukan.", id), http.StatusNotFound)
		return
	} else if err != nil {
		http.Error(w, "Gagal mengambil data: "+err.Error(), http.StatusInternalServerError)
		return
	}

	json.NewEncoder(w).Encode(p)
}

// 7. Handler: Update Pegawai (UPDATE)
func updatePegawai(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	params := mux.Vars(r)
	id := params["id"]

	var p Pegawai
	if err := json.NewDecoder(r.Body).Decode(&p); err != nil {
		http.Error(w, "Gagal memproses request body", http.StatusBadRequest)
		return
	}

	sqlStatement := `UPDATE pegawai SET nama=?, jabatan=?, email=? WHERE id=?`
	result, err := db.Exec(sqlStatement, p.Nama, p.Jabatan, p.Email, id)

	if err != nil {
		http.Error(w, "Gagal memperbarui data: "+err.Error(), http.StatusInternalServerError)
		return
	}

	rowsAffected, _ := result.RowsAffected()
	if rowsAffected == 0 {
		http.Error(w, fmt.Sprintf("Pegawai dengan ID %s tidak ditemukan.", id), http.StatusNotFound)
		return
	}

	p.ID, _ = strconv.Atoi(id)
	json.NewEncoder(w).Encode(map[string]interface{}{
		"message": fmt.Sprintf("Data pegawai ID %s berhasil diperbarui!", id),
		"data":    p,
	})
}

// 8. Handler: Delete Pegawai (DELETE)
func deletePegawai(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	params := mux.Vars(r)
	id := params["id"]

	sqlStatement := `DELETE FROM pegawai WHERE id=?`
	result, err := db.Exec(sqlStatement, id)

	if err != nil {
		http.Error(w, "Gagal menghapus data: "+err.Error(), http.StatusInternalServerError)
		return
	}

	rowsAffected, _ := result.RowsAffected()
	if rowsAffected == 0 {
		http.Error(w, fmt.Sprintf("Pegawai dengan ID %s tidak ditemukan.", id), http.StatusNotFound)
		return
	}

	json.NewEncoder(w).Encode(map[string]string{
		"message": fmt.Sprintf("Data pegawai ID %s berhasil dihapus.", id),
	})
}

// 9. Fungsi Utama (Main)
func main() {
	router := mux.NewRouter()

	// --- ENDPOINT CRUD ---
	router.HandleFunc("/pegawai", createPegawai).Methods("POST")        // CREATE
	router.HandleFunc("/pegawai", getPegawai).Methods("GET")            // READ ALL
	router.HandleFunc("/pegawai/{id}", getPegawaiByID).Methods("GET")   // READ ONE
	router.HandleFunc("/pegawai/{id}", updatePegawai).Methods("PUT")    // UPDATE
	router.HandleFunc("/pegawai/{id}", deletePegawai).Methods("DELETE") // DELETE

	fmt.Println("Server berjalan di http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", router))
}
