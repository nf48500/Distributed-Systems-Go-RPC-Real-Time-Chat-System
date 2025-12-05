# Distributed-Systems-Go-RPC-Real-Time-Chat-System

✅ README.md
# Real-Time RPC Chat System (Go Concurrency)
This project is an implementation of **Assignment 05** for the Distributed Systems course.  
The goal is to modify a basic RPC chat system to support **real-time broadcasting** using:
- Goroutines  
- Channels  
- Mutex (for synchronized shared data)  
- Concurrent message sending/receiving  
---
## 📌 Features
### ✔ Real-time Broadcasting  
When any client sends a message, it is broadcasted to **all other connected clients** (no self-echo).
### ✔ Join Notification  
When a new client joins, the server immediately notifies all existing clients:
User [ID] joined
### ✔ Concurrency  
- Each client has its own message channel.  
- Goroutines handle concurrent I/O.  
- Mutex protects the shared `clients` map.
---
## 📁 Project Structure

/assignment go │── main.go      → RPC Server (broadcast + join handling) │── client.go    → Client program │── README.md

---
## 🛠 Requirements
- Go 1.18+  
- Any terminal (Windows CMD, PowerShell, Linux shell, or VS Code)
Check installation:
```bash
go version
---

🚀 Running the Project

1️⃣ Start the Server

In the project folder:

go run main.go

Expected output:

Server running on port 9000...

---
2️⃣ Start Multiple Clients
Open two or more new terminals and run:
go run client.go
The program will ask for a username:
Enter your ID: user1
Run again in another terminal:
Enter your ID: user2

---

💬 Example Output

On user1 terminal:

[SERVER]: User user2 joined
[user2]: hello

On user2 terminal:

> hello
---
🧠 How It Works (Explanation)
ChatServer.Join()
Adds the client to the shared map
Creates a channel for the user

Broadcasts “User X joined”
ChatServer.Send()
Sends any new message to all clients except the sender
broadcast()
Uses a Mutex lock to safely loop through clients
Sends messages using Go channels
---
🔗 Submission Instructions
1. Push the project files to a new GitHub repository.
2. Make sure the repo contains:
main.go
client.go
README.md
3. Submit the GitHub link in your LMS assignment page.
---
📌 Notes
This repo should not reuse any previously submitted repository.
Make sure the server stays running when testing multiple clients.
---
📄 Author
Nourhan Fayad
Assignment 05 – Distributed Systems
Go RPC Real-Time Chat System
