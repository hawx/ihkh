package main

import (
	"cmp"
	"embed"
	"flag"
	"fmt"
	"html/template"
	"io/fs"
	"log"
	"net/http"
	"os"
	"strconv"

	"hawx.me/code/ihkh/flickr"
	"hawx.me/code/ihkh/handler"
	"hawx.me/code/route"
	"hawx.me/code/serve"
)

//go:embed web
var webFS embed.FS

func main() {
	const usage = `Usage: ihkh [OPTIONS]

	A minimalist Flickr viewer.

 OPTIONS
	 --user-id ID      # Your Flickr userid, like XXXXXXXX@XXX
	 --api-key KEY     # Your Flickr API key
	 --page-size NUM   # Number of photos per page (default: 10)
	 --web PATH        # Path to 'web' directory (default: 'web')

	 --port PORT       # Port to serve on (default: 8080)
	 --socket PATH     # Socket to serve at, instead
`

	var (
		port     = flag.String("port", cmp.Or(os.Getenv("PORT"), "8080"), "")
		socket   = flag.String("socket", os.Getenv("SOCKET"), "")
		userID   = flag.String("user-id", os.Getenv("USERID"), "")
		apiKey   = flag.String("api-key", os.Getenv("APIKEY"), "")
		pageSize = flag.Int("page-size", 10, "")
	)

	flag.Usage = func() { fmt.Fprint(os.Stderr, usage) }
	flag.Parse()

	if ps := os.Getenv("PAGESIZE"); ps != "" {
		if parsed, err := strconv.Atoi(ps); err == nil {
			pageSize = &parsed
		}
	}

	if p := os.Getenv("APIKEYPATH"); p != "" {
		data, _ := os.ReadFile(p)
		*apiKey = string(data)
	}

	client := flickr.New(*apiKey)

	user, err := client.UserInfo(*userID)
	if err != nil {
		log.Println(err)
		return
	}

	staticFS, _ := fs.Sub(webFS, "web/static")
	templateFS, _ := fs.Sub(webFS, "web/template")
	staticHash, _ := serve.HashFS(staticFS)

	templates, err := template.New("").Funcs(template.FuncMap{
		"staticHash": func() string { return staticHash },
	}).ParseFS(templateFS, "*.gotmpl")
	if err != nil {
		log.Println(err)
		return
	}

	userInfo := handler.UserInfo{
		ID:         *userID,
		PhotosURL:  user.PhotosURL,
		ProfileURL: user.ProfileURL,
		UserName:   user.Username,
		RealName:   user.Realname,
	}

	index := handler.Index(client, userInfo, *pageSize, templates)
	route.HandleFunc("/:page", index.Show())

	sets := handler.Sets(client, userInfo, *pageSize, templates)
	route.HandleFunc("/sets", sets.List())
	route.HandleFunc("/sets/:param", sets.Show())
	route.HandleFunc("/sets/:param/:page", sets.Show())

	tags := handler.Tags(client, userInfo, *pageSize, templates)
	route.HandleFunc("/tags", tags.List())
	route.HandleFunc("/tags/:param", tags.Show())
	route.HandleFunc("/tags/:param/:page", tags.Show())

	route.Handle("/public/*path", http.StripPrefix("/public", http.FileServerFS(staticFS)))

	serve.Serve(*port, *socket, route.Default)
}
