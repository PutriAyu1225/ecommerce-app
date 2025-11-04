# 🛒 E-Commerce API

[![Go Version](https://img.shields.io/badge/Go-1.21-blue?style=flat-square)](https://golang.org/)
[![License](https://img.shields.io/badge/License-MIT-green?style=flat-square)](LICENSE)

🎉 **E-Commerce API** adalah backend aplikasi e-commerce modern yang dibangun dengan **Golang** dan **Fiber**, mendukung **multi-seller**, sistem **keranjang belanja**, dan **checkout**, lengkap dengan dokumentasi **Swagger**.

---

## 🚀 Fitur Unggulan

| Fitur                | Deskripsi                                         |
| -------------------- | ------------------------------------------------- |
| 🔐 Autentikasi JWT   | Registrasi & login aman untuk user dan seller     |
| 🛍️ CRUD Produk      | Seller dapat menambah, mengubah, menghapus produk |
| 🛒 Keranjang Belanja | Setiap user punya cart pribadi                    |
| 💳 Checkout & Order  | Proses checkout dan manajemen pesanan otomatis    |
| 📦 Multi-Seller      | Mendukung beberapa seller dalam satu platform     |
| 📄 Swagger Docs      | Dokumentasi API interaktif & mudah digunakan      |
| 🔑 Utility           | Tools hashing password & helper functions         |

---

## 🏗️ Teknologi

* **Golang 1.21+**: Backend API yang cepat dan ringan
* **Fiber**: Framework web high-performance
* **PostgreSQL**: Database relasional untuk data aplikasi
* **JWT**: Token-based authentication
* **Swagger/OpenAPI**: Dokumentasi API interaktif

---

## 📁 Struktur Project

```bash
ecommerce-app/
├── config/         # Konfigurasi database & environment variables
├── controllers/    # Logika bisnis & pengaturan alur aplikasi
├── handlers/       # Endpoint handlers untuk routing HTTP
├── middleware/     # JWT, validasi & keamanan
├── models/         # Struct model untuk database
├── migrations/     # Skrip migration & pengelolaan skema DB
├── routes/         # Setup routing API
├── util/           # Utility (misal: hashing password, helper functions)
├── main.go         # Entry point aplikasi
└── go.mod          # Dependency management
```

