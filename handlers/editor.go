package handlers

import (
	"encoding/json"
	"io"
	"log"
	"net/http"

	configuration "github.com/oktalz/present/config"
	"github.com/oktalz/present/data"
)

func isEditorAdmin(config configuration.Config, r *http.Request) bool {
	if config.Security.AdminPwd == "" {
		return true
	}
	_, adminPrivileges := cookieAuth(config.Security.UserPwd, config.Security.AdminPwd, r)
	if config.Security.AdminPwdDisable && !adminPrivileges {
		return true
	}
	return adminPrivileges
}

func Editor(editorPage []byte, config configuration.Config) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = cookieIDValue(w, r)
		if !isEditorAdmin(config, r) {
			LoginRedirect(w, r, "/editor")
			return
		}
		w.Header().Set("Content-Type", "text/html")
		_, err := w.Write(editorPage)
		if err != nil {
			log.Println(err)
		}
	})
}

func EditorAPIFiles(config configuration.Config) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !isEditorAdmin(config, r) {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		files, err := data.ListSlideFiles()
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(files)
	})
}

func EditorAPIFile(config configuration.Config) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !isEditorAdmin(config, r) {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}

		name := r.URL.Query().Get("name")
		if name == "" {
			http.Error(w, "name parameter required", http.StatusBadRequest)
			return
		}

		switch r.Method {
		case http.MethodGet:
			content, err := data.ReadSlideFile(name)
			if err != nil {
				http.Error(w, err.Error(), http.StatusNotFound)
				return
			}
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(data.SlideFile{Name: name, Content: content})
		case http.MethodPut:
			body, err := io.ReadAll(r.Body)
			if err != nil {
				http.Error(w, err.Error(), http.StatusBadRequest)
				return
			}
			var req data.SlideFile
			if err := json.Unmarshal(body, &req); err != nil {
				http.Error(w, err.Error(), http.StatusBadRequest)
				return
			}
			if err := data.WriteSlideFile(name, req.Content); err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
		default:
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		}
	})
}
