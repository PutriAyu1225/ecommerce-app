# 🛒 E-Commerce API

[![Go Version](https://img.shields.io/badge/Go-1.21-blue)](https://golang.org/)
[![License](https://img.shields.io/badge/License-MIT-green)](LICENSE)

E-Commerce API ini dibuat menggunakan **Golang** dan **Fiber** untuk membangun backend e-commerce yang mendukung **multi-seller**, **cart**, dan **checkout system**.

---

## 🚀 Fitur

* 🔐 Registrasi & Login dengan JWT
* 🛍️ CRUD Produk (untuk seller)
* 🛒 Keranjang belanja per user
* 💳 Checkout dan order management
* 📦 Multi-seller support
* 📄 Dokumentasi API dengan Swagger

---

## 🏗️ Teknologi

* **Golang** sebagai bahasa backend
* **Fiber** framework untuk REST API
* **PostgreSQL** sebagai database
* **JWT** untuk autentikasi
* **Swagger** untuk dokumentasi API

---

## 📁 Struktur Project

```
ecommerce-app/
├── config/         # Konfigurasi database & env
├── controllers/    # Controller untuk logika 
├── handlers/       # Endpoint handlers
├── middleware/     # Middleware JWT & validasi
├── models/         # Struct model untuk DB
├── migrations/     # Migration database
├── routes/         # Setup routing
├── util/           # utility 
├── main.go         # Entry point aplikasi
└── go.mod
