package server

import (
	"log"
	"net/http"
)

func Init() {
	// Устанавливаем обработчик для статических файлов
	fs := http.FileServer(http.Dir("./web"))

	// Обработчик для корневого пути
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/" {
			http.ServeFile(w, r, "./web/index.html")
			return
		}
		// Если запрашивается не корневой путь, передаем управление статическому серверу
		fs.ServeHTTP(w, r)
	})

	// Запускаем сервер на порту 7540
	port := ":7540"
	log.Printf("Сервер запущен на http://localhost%s\n", port)
	err := http.ListenAndServe(port, nil)
	if err != nil {
		log.Fatal(err)
	}
}
