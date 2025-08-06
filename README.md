# goStateControllerDemo
Quick example of a go state controller go routine single source of truth to handle all spawned go routines creating them on true and killing them on false. 

go run main.go output:
 ```
··• go run .
2025/08/06 16:03:47 Node is now ACTIVE...
2025/08/06 16:03:47 🚀 Running job: Metrics Logger
2025/08/06 16:03:47 🚀 Running job: Heartbeat Pinger
2025/08/06 16:03:47 🚀 Running job: Scheduled Sync
2025/08/06 16:03:48 ✅ Job complete: Heartbeat Pinger
2025/08/06 16:03:48 ✅ Job complete: Metrics Logger
2025/08/06 16:03:48 ✅ Job complete: Scheduled Sync
2025/08/06 16:03:54 🛑 Shutting down job: Metrics Logger
2025/08/06 16:03:54 🛑 Shutting down job: Heartbeat Pinger
2025/08/06 16:03:54 Node is INACTIVE
2025/08/06 16:03:54 🛑 Shutting down job: Scheduled Sync
2025/08/06 16:04:01 Node is now ACTIVE...
2025/08/06 16:04:01 🚀 Running job: Metrics Logger
2025/08/06 16:04:01 🚀 Running job: Scheduled Sync
2025/08/06 16:04:01 🚀 Running job: Heartbeat Pinger
2025/08/06 16:04:02 ✅ Job complete: Heartbeat Pinger
2025/08/06 16:04:02 ✅ Job complete: Scheduled Sync
2025/08/06 16:04:02 ✅ Job complete: Metrics Logger
 ```
