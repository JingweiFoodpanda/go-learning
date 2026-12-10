package main

import (
	"database/sql"
	"errors"
	"fmt"
	"net/http"
	"strconv"
)

const (
	loggedInUserKey = "logged_in_user_email"
)

func (app *application) readIntWithDefault(r *http.Request, key string, dvalue int) int {
	v, err := strconv.Atoi(r.URL.Query().Get(key))
	if err != nil {
		return dvalue
	}
	return v
}

func (app *application) home(w http.ResponseWriter, r *http.Request) {
	page := app.readIntWithDefault(r, "page", 1)
	if page < 1 {
		page = 1
	}

	pageSize := app.readIntWithDefault(r, "page_size", 10)
	if pageSize < 1 || pageSize > 100 {
		pageSize = 10
	}

	filter := Filter{
		Page:     page,
		PageSize: pageSize,
		OrderBy:  r.URL.Query().Get("order_by"),
		Query:    r.URL.Query().Get("q"),
	}

	posts, metadata, err := app.postRepo.GetAll(filter)
	if err != nil {
		app.errorLog.Printf("failed to fetch posts: %v", err)
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}

	app.render(w, r, "index.html", &templateData{
		Posts:    posts,
		Metadata: metadata,
		Filter:   filter,
	})
}

func (app *application) login(w http.ResponseWriter, r *http.Request) {
	app.render(w, r, "login.html", &templateData{
		Form: NewForm(nil),
	})
}

func (app *application) logout(w http.ResponseWriter, r *http.Request) {
	app.session.Remove(r, loggedInUserKey)
	app.session.Put(r, "flash", "You are logged out")

	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func (app *application) loginPost(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		http.Error(w, http.StatusText(http.StatusBadRequest), http.StatusBadRequest)
		return
	}

	form := NewForm(r.PostForm)
	form.Required("email", "password").
		MaxLength("email", 50).
		MaxLength("password", 20).
		MinLength("password", 6).
		MinLength("email", 3).
		MatchesPattern("email", EmailRX)

	if !form.Valid() {
		app.errorLog.Printf("Invalid form: %+v ", form.Errors)
		form.Errors.Add("generic", "The data you typed is not valid.")
		app.render(w, r, "login.html", &templateData{
			Form: form,
		})
		return
	}

	email := form.Get("email")
	password := form.Get("password")
	id, err := app.userRepo.Authenticate(email, password)
	if err != nil {
		form.Errors.Add("generic", err.Error())
		app.render(w, r, "login.html", &templateData{
			Form: form,
		})
		return
	}

	// logged in
	app.session.Put(r, loggedInUserKey, email)
	app.infoLog.Printf("Logged in user id: %d", id)

	app.session.Put(r, "flash", "Logged in successfully")
	http.Redirect(w, r, "/submit", http.StatusSeeOther)
}

func (app *application) register(w http.ResponseWriter, r *http.Request) {
	app.render(w, r, "register.html", &templateData{
		Form: NewForm(nil),
	})
}

func (app *application) registerPost(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		http.Error(w, http.StatusText(http.StatusBadRequest), http.StatusBadRequest)
		return
	}

	form := NewForm(r.PostForm)
	form.Required("email", "password", "name").
		MaxLength("email", 50).
		MaxLength("password", 20).
		MinLength("password", 6).
		MinLength("email", 3).
		MatchesPattern("email", EmailRX).
		MinLength("name", 2)

	if !form.Valid() {
		app.errorLog.Printf("Invalid form: %+v ", form.Errors)
		form.Errors.Add("generic", "The data you typed is not valid.")
		app.render(w, r, "register.html", &templateData{
			Form: form,
		})
		return
	}

	email := form.Get("email")
	password := form.Get("password")
	name := form.Get("name")

	err := app.userRepo.RegisterUser(name, email, password)
	if err != nil {
		form.Errors.Add("generic", err.Error())
		app.render(w, r, "register.html", &templateData{
			Form: form,
		})
		return
	}

	app.infoLog.Printf("Registered.")
	app.session.Put(r, "flash", "You're registered successfully!")
	http.Redirect(w, r, "/login", http.StatusSeeOther)
}

func (app *application) about(w http.ResponseWriter, r *http.Request) {
	app.render(w, r, "about.html", nil)
}

func (app *application) submit(w http.ResponseWriter, r *http.Request) {
	app.render(w, r, "submit.html", &templateData{
		Form: NewForm(nil),
	})
}

func (app *application) submitPost(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		http.Error(w, http.StatusText(http.StatusBadRequest), http.StatusBadRequest)
		return
	}
	form := NewForm(r.PostForm)
	form.Required("title", "url").
		MaxLength("title", 255).
		MinLength("title", 3)

	if !form.Valid() {
		form.Errors.Add("generic", "The data you typed is not valid.")
		app.render(w, r, "submit.html", &templateData{
			Form: form,
		})
		return
	}

	title := form.Get("title")
	url := form.Get("url")
	user := app.getUserFromContext(r.Context())
	id, err := app.postRepo.CreatePost(title, url, user.ID)
	if err != nil {
		app.errorLog.Println(err)
		form.Errors.Add("generic", "Creation of post failed.")
		app.render(w, r, "submit.html", &templateData{
			Form: form,
		})
		return
	}

	app.infoLog.Printf("Post created: %d", id)
	app.session.Put(r, "flash", "You've submitted successfully!")
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func (app *application) vote(w http.ResponseWriter, r *http.Request) {
	postID, err := strconv.Atoi(r.PathValue("id"))
	if err != nil || postID <= 0 {
		app.session.Put(r, "flash", "Invalid post.")
		http.Redirect(w, r, "/", http.StatusSeeOther)
		return
	}

	user := app.getUserFromContext(r.Context())

	err = app.postRepo.AddVote(user.ID, postID)
	if err != nil {
		app.errorLog.Println(err)
		app.session.Put(r, "flash", "You've failed to add a vote.")
		http.Redirect(w, r, "/", http.StatusSeeOther)
		return
	}
	app.infoLog.Printf("Vote added: %d", postID)
	app.session.Put(r, "flash", "You've successfully added a vote.")
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func (app *application) postShow(w http.ResponseWriter, r *http.Request) {
	_, post, comments, ok := app.loadPostAndComments(w, r)
	if !ok {
		return
	}

	app.render(w, r, "comments.html", &templateData{
		Form:     NewForm(r.PostForm),
		Post:     post,
		Comments: comments,
	})
}

func (app *application) postComment(w http.ResponseWriter, r *http.Request) {
	postID, post, comments, ok := app.loadPostAndComments(w, r)
	if !ok {
		return
	}

	user := app.getUserFromContext(r.Context())

	if err := r.ParseForm(); err != nil {
		http.Error(w, http.StatusText(http.StatusBadRequest), http.StatusBadRequest)
		return
	}

	form := NewForm(r.PostForm)
	form.Required("comment").
		MinLength("comment", 5).
		MaxLength("comment", 160)

	if !form.Valid() {
		form.Errors.Add("generic", "The comment you typed is not valid.")
		app.render(w, r, "comments.html", &templateData{
			Form:     form,
			Post:     post,
			Comments: comments,
		})
		return
	}

	redirectURL := fmt.Sprintf("/posts/%d", postID)
	_, err := app.postRepo.AddComment(user.ID, postID, r.FormValue("comment"))
	if err != nil {
		app.errorLog.Println(err)
		http.Redirect(w, r, redirectURL, http.StatusSeeOther)
		return
	}

	app.infoLog.Printf("Comment added: %d", postID)
	app.session.Put(r, "flash", "Comment added.")
	http.Redirect(w, r, redirectURL, http.StatusSeeOther)
	return
}

func (app *application) loadPostAndComments(w http.ResponseWriter, r *http.Request) (int, *Post, []Comment, bool) {
	postID, err := strconv.Atoi(r.PathValue("id"))
	if err != nil || postID <= 0 {
		app.session.Put(r, "flash", "Invalid post.")
		http.Redirect(w, r, "/", http.StatusSeeOther)
		return 0, nil, nil, false
	}

	post, err := app.postRepo.GetByID(postID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			app.session.Put(r, "flash", "Post not found.")
			http.Redirect(w, r, "/", http.StatusSeeOther)
			return 0, nil, nil, false
		}
		app.errorLog.Println(err)
		http.Redirect(w, r, "/", http.StatusSeeOther)
		return 0, nil, nil, false
	}

	comments, err := app.postRepo.GetComments(postID)
	if err != nil {
		app.errorLog.Println(err)
		http.Redirect(w, r, "/", http.StatusSeeOther)
		return 0, nil, nil, false
	}

	return postID, post, comments, true
}
