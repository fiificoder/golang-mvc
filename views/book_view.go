package views

import (
	"html/template"
	"net/http"

	"github.com/fiificoder/mvc-book-app/models"
)

type BookView struct {
	templates *template.Template
}

// NewBookView creates a new view with HTML templates
func NewBookView() *BookView {
	return &BookView{
		templates: template.Must(template.New("").Parse(`
{{define "list"}}
<!DOCTYPE html>
<html>
<head>
    <title>Book Library - MVC Demo</title>
    <style>
        * { margin: 0; padding: 0; box-sizing: border-box; }
        body { 
            font-family: 'Segoe UI', Tahoma, Geneva, Verdana, sans-serif;
            background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
            min-height: 100vh;
            padding: 40px 20px;
        }
        .container { max-width: 1000px; margin: 0 auto; }
        h1 { 
            color: white; text-align: center; margin-bottom: 10px;
            font-size: 2.5em; text-shadow: 2px 2px 4px rgba(0,0,0,0.3);
        }
        .subtitle {
            color: rgba(255,255,255,0.9); text-align: center;
            margin-bottom: 30px; font-size: 1.1em;
        }
        .stats {
            background: rgba(255,255,255,0.95); padding: 15px;
            border-radius: 10px; margin-bottom: 20px; text-align: center;
            font-weight: bold; color: #667eea;
        }
        table { 
            width: 100%; border-collapse: collapse; background: white;
            border-radius: 10px; overflow: hidden;
            box-shadow: 0 10px 30px rgba(0,0,0,0.3);
        }
        th, td { padding: 15px; text-align: left; }
        th { 
            background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
            color: white; font-weight: 600; text-transform: uppercase;
            font-size: 0.9em; letter-spacing: 1px;
        }
        tr:nth-child(even) { background-color: #f8f9fa; }
        tr:hover { background-color: #e9ecef; transition: 0.3s; }
        .add-form { 
            background: white; padding: 30px; margin: 30px 0;
            border-radius: 10px; box-shadow: 0 10px 30px rgba(0,0,0,0.3);
        }
        .add-form h2 { color: #667eea; margin-bottom: 20px; }
        .form-group { margin-bottom: 15px; }
        input { 
            width: 100%; padding: 12px; border: 2px solid #e0e0e0;
            border-radius: 5px; font-size: 1em; transition: border 0.3s;
        }
        input:focus { outline: none; border-color: #667eea; }
        button { 
            background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
            color: white; padding: 12px 30px; border: none;
            border-radius: 5px; cursor: pointer; font-size: 1em;
            font-weight: 600; width: 100%; transition: transform 0.2s;
        }
        button:hover { 
            transform: translateY(-2px);
            box-shadow: 0 5px 15px rgba(102, 126, 234, 0.4);
        }
        .badge {
            display: inline-block; padding: 5px 10px;
            background: #667eea; color: white; border-radius: 20px;
            font-size: 0.8em;
        }
        .file-info {
            background: rgba(255,255,255,0.1); padding: 15px;
            border-radius: 10px; margin-bottom: 20px; color: white;
            font-size: 0.9em;
        }
    </style>
</head>
<body>
    <div class="container">
        <h1>📚 Book Library</h1>
        <p class="subtitle">MVC Pattern - Separated File Structure</p>
        
        <div class="file-info">
            <strong>🎨 Rendered by:</strong> views/book_view.go
        </div>

        <div class="stats">
            📖 Total Books in Library: {{.Count}} books
        </div>

        <table>
            <thead>
                <tr>
				<th>ID</th>
                    <th>Title</th>
                    <th>Author</th>
                    <th>Year</th>
                </tr>
            </thead>
            <tbody>
                {{range .Books}}
                <tr>
                    <td><span class="badge">{{.ID}}</span></td>
                    <td><strong>{{.Title}}</strong></td>
                    <td>{{.Author}}</td>
                    <td>{{.Year}}</td>
                </tr>
                {{end}}
            </tbody>
        </table>

        <div class="add-form">
            <h2>➕ Add New Book</h2>
            <form action="/add" method="POST">
                <div class="form-group">
                    <input type="text" name="title" placeholder="📖 Book Title" required>
                </div>
                <div class="form-group">
                    <input type="text" name="author" placeholder="✍️ Author Name" required>
                </div>
                <div class="form-group">
                    <input type="number" name="year" placeholder="📅 Publication Year" required min="1000" max="2025">
                </div>
                <button type="submit">Add Book to Library</button>
            </form>
        </div>
    </div>
</body>
</html>
{{end}}

{{define "success"}}
<!DOCTYPE html>
<html>
<head>
    <title>Success!</title>
    <style>
        body { 
            font-family: 'Segoe UI', Tahoma, Geneva, Verdana, sans-serif;
            background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
            min-height: 100vh; display: flex; align-items: center;
            justify-content: center; padding: 20px;
        }
        .success-box {
            background: white; padding: 40px; border-radius: 10px;
            text-align: center; box-shadow: 0 10px 30px rgba(0,0,0,0.3);
            max-width: 500px;
        }
        .success-icon { font-size: 4em; margin-bottom: 20px; }
        h2 { color: #4CAF50; margin-bottom: 20px; }
        a {
            display: inline-block;
            background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
            color: white; padding: 12px 30px; border-radius: 5px;
            text-decoration: none; font-weight: 600; transition: transform 0.2s;
        }
        a:hover { transform: translateY(-2px); }
    </style>
</head>
<body>
    <div class="success-box">
        <div class="success-icon">✅</div>
        <h2>Book Added Successfully!</h2>
        <p>Your book has been added to the library.</p>
        <br>
        <a href="/">← Back to Library</a>
    </div>
</body>
</html>
{{end}}

{{define "error"}}
<!DOCTYPE html>
<html>
<head>
    <title>Error</title>
    <style>
        body { 
            font-family: 'Segoe UI', Tahoma, Geneva, Verdana, sans-serif;
            background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
            min-height: 100vh; display: flex; align-items: center;
            justify-content: center; padding: 20px;
        }
        .error-box {
            background: white; padding: 40px; border-radius: 10px;
            text-align: center; box-shadow: 0 10px 30px rgba(0,0,0,0.3);
            max-width: 500px;
        }
        .error-icon { font-size: 4em; margin-bottom: 20px; }
        h2 { color: #f44336; margin-bottom: 20px; }
        .error-message { color: #666; margin-bottom: 20px; }
        a {
            display: inline-block;
            background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
            color: white; padding: 12px 30px; border-radius: 5px;
            text-decoration: none; font-weight: 600; transition: transform 0.2s;
        }
        a:hover { transform: translateY(-2px); }
    </style>
</head>
<body>
    <div class="error-box">
        <div class="error-icon">❌</div>
        <h2>Oops! Something went wrong</h2>
        <p class="error-message">{{.}}</p>
        <a href="/">← Back to Library</a>
    </div>
</body>
</html>
{{end}}
		`)),
	}
}

type BookListData struct {
	Books []models.Book
	Count int
}

func (v *BookView) RenderBookList(w http.ResponseWriter, books []models.Book, count int) {
	data := BookListData{
		Books: books,
		Count: count,
	}
	v.templates.ExecuteTemplate(w, "list", data)
}

func (v *BookView) RenderSuccess(w http.ResponseWriter) {
	v.templates.ExecuteTemplate(w, "success", nil)
}

func (v *BookView) RenderError(w http.ResponseWriter, errMsg string) {
	v.templates.ExecuteTemplate(w, "error", errMsg)
}