package main

import (
	"encoding/json"
	"html/template"
	"log"
	"net/http"
	"os"
)

const apiURL = "https://personal-cer0o0ou-dev.outsystems.app/Countries/rest/Countries/Get"

type Country struct {
	ID   int    `json:"Id"`
	Name string `json:"Name"`
	Code string `json:"Code"`
}

var page = template.Must(template.New("countries").Parse(`
<!DOCTYPE html>
<html>
<head>
<meta charset="UTF-8">
<title>Countries</title>

<style>
body{
	font-family:Arial,sans-serif;
	margin:40px;
}

table{
	border-collapse:collapse;
	width:500px;
}

th,td{
	border:1px solid #ccc;
	padding:8px;
}

th{
	background:#f2f2f2;
}
</style>

</head>
<body>

<h2>Countries</h2>

<table>

<tr>
<th>Name</th>
<th>Code</th>
</tr>

{{range .}}
<tr>
<td>{{.Name}}</td>
<td>{{.Code}}</td>
</tr>
{{end}}

</table>

</body>
</html>
`))

func handler(w http.ResponseWriter, r *http.Request) {

	resp, err := http.Get(apiURL)
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	defer resp.Body.Close()

	var countries []Country

	err = json.NewDecoder(resp.Body).Decode(&countries)
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}

	page.Execute(w, countries)
}

func main() {

	http.HandleFunc("/", handler)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("Server started on port %s", port)

	log.Fatal(http.ListenAndServe(":"+port, nil))
}