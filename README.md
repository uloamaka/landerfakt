# 🌍 Landerfakt — Country Currency & Exchange API

A RESTful API built with **Go (Gin, GORM)** that fetches and caches **country data** and **exchange rates** from external APIs, computes estimated GDPs, stores them in a MySQL database, and provides CRUD endpoints — including a generated **summary image**.

---

## 🚀 Features

- Fetch & cache country data and exchange rates
- Compute estimated GDPs dynamically
- CRUD operations for country data
- Serve a generated summary image
- Centralized validation and error handling
- Docker & environment-based configuration

---

## 🧩 Functionalities Overview

| Endpoint | Method | Description |
|-----------|---------|-------------|
| `/countries/refresh` | `POST` | Fetch all countries and exchange rates, store in DB, generate summary image |
| `/countries` | `GET` | Get all countries (supports filtering and sorting) |
| `/countries/:name` | `GET` | Get one country by name |
| `/countries/:name` | `DELETE` | Delete a country record |
| `/status` | `GET` | Show total countries and last refresh timestamp |
| `/countries/image` | `GET` | Serve generated summary image |

---

## ⚙️ Dependencies

Before running locally, ensure you have:

| Dependency | Version / Notes |
|-------------|----------------|
| [Go](https://go.dev/doc/install) | ≥ 1.20 |
| [MySQL](https://dev.mysql.com/downloads/mysql/) | ≥ 8.0 |
| [Redis](https://redis.io/download/) | ≥ 7.0 |
| [Docker](https://www.docker.com/) *(optional)* | for containerized setup |
| [Git](https://git-scm.com/) | latest |

## 💻 Run Locally
1. Clone the repo
git clone https://github.com/<your-username>/landerfakt.git
cd landerfakt

2. Configure .env

Update your database credentials and Redis connection details.

3. Start MySQL and Redis
sudo service mysql start
sudo service redis-server start

4. Run database migrations (if implemented)
go run main.go migrate

5. Run the server
go run main.go


or build and run:

go build -o landerfakt
./landerfakt


## Server will start at:

http://localhost:8080

## 🧪 Example API Usage
Refresh Data
POST /countries/refresh


## Fetches all countries and exchange rates, stores them, and generates cache/summary.png.

### Get All Countries
GET /countries?region=Africa&sort=gdp_desc

### Get a Country by Name
GET /countries/Nigeria

### Delete a Country
DELETE /countries/Ghana

### Get API Status
GET /status

### Get Summary Image
GET /countries/image

## External APIs

Countries API: https://restcountries.com/v2/all?fields=name,capital,region,population,flag,currencies

Exchange Rate API: https://open.er-api.com/v6/latest/USD

Install dependencies (Ubuntu example):

```bash
sudo apt update
sudo apt install -y golang-go mysql-server redis-server git

SSH into your EC2 instance

ssh -i your-key.pem ubuntu@<your-ec2-public-ip>


Install dependencies

sudo apt update
sudo apt install -y golang-go mysql-server redis-server git


Clone your project

git clone https://github.com/<your-username>/landerfakt.git
cd landerfakt


Configure environment

cp .env.example .env
nano .env


Build and run the app

go build -o landerfakt
./landerfakt


Allow inbound traffic (Security Group)

Open port 8080 in your AWS Security Group.

Access your app via:
http://<your-ec2-public-ip>:8080