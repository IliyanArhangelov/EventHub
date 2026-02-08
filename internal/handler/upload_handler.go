package handler

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"time"
)

// UploadFile приема POST заявка с файл и го запазва
func UploadFile(w http.ResponseWriter, r *http.Request) {
	// 1. Ограничаваме размера на файла до 10MB
	r.ParseMultipartForm(10 << 20)

	// 2. Взимаме файла от формата (ключ "file")
	file, handler, err := r.FormFile("file")
	if err != nil {
		http.Error(w, "Error retrieving file", http.StatusBadRequest)
		return
	}
	defer file.Close()

	// 3. Създаваме уникално име за файла
	// Пример: 1715623_avatar.jpg (Timestamp + оригинално име)
	filename := fmt.Sprintf("%d_%s", time.Now().Unix(), handler.Filename)

	// 4. Подготвяме пътя за запис (папка "uploads")
	// Важно: Папката трябва да съществува!
	dstPath := filepath.Join("uploads", filename)

	dst, err := os.Create(dstPath)
	if err != nil {
		http.Error(w, "Error saving file on server", http.StatusInternalServerError)
		return
	}
	defer dst.Close()

	// 5. Копираме съдържанието
	if _, err := io.Copy(dst, file); err != nil {
		http.Error(w, "Error writing file", http.StatusInternalServerError)
		return
	}

	// 6. Връщаме пълния URL към картинката
	// Внимание: Този URL предполага, че сървърът върви на localhost:8080
	fileURL := fmt.Sprintf("http://localhost:8080/uploads/%s", filename)

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]string{"url": fileURL})
}
