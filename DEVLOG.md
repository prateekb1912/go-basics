# Devlog

## 2026-12-26: ex 1, part 1
- Done: POST /notes with in-memory store, table test passing with -race
- Learned: 
    - So, to build a HTTP server in Golang with net/http, we need 
        1. Server (http.Server)
        2. Router (http.ServeMux)
        3. Handler (something which actually handles the routes)
        4. Request (http.Request)
        5. Response (http.ResponseWriter)
    - The flow looks like this:
        1. main: http.Server with address, handler, etc.
        2. handler: create a handler with a store (in-memory storage), mux handles the function associated with route:
            	mux.HandleFunc("POST /notes", h.create)
        3. Here, the handler then creates the note and stores it in our in-memory store.
    
    - How to build in-memory store:
        - define a store struct with  - mux (to lock the store for concurrent requests) and then store with the actual objects (notes in our case)
        - initialize the store with empty when the handler is initalized in main 
        - add Create/Get methods using the mutex and add simply.

- Next: write `Store.Get(id int) (Note, bool)` in store.go, then the get handler