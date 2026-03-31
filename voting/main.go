package main

import (
	"crypto/rand"
	"database/sql"
	"encoding/json"
	"fmt"
	"html/template"
	"io"
	"log"
	"math/big"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	_ "github.com/go-sql-driver/mysql"
	gomail "gopkg.in/gomail.v2"
)

var DB *sql.DB

func initDB() {
	dsn := getEnv("DB_DSN", "root:1234@tcp(127.0.0.1:3306)/botohan?parseTime=true&charset=utf8mb4")
	var err error
	DB, err = sql.Open("mysql", dsn)
	if err != nil { log.Fatalf("could not open database: %v", err) }
	if err = DB.Ping(); err != nil { log.Fatalf("could not reach database: %v", err) }
	DB.SetMaxOpenConns(25); DB.SetMaxIdleConns(10); DB.SetConnMaxLifetime(5 * time.Minute)
	log.Println("✅  Database connected")
}

// ─── Models ───────────────────────────────────────────────────

type Resident struct {
	ID                int
	FirstName         string
	LastName          string
	Email             string
	District          string
	IDPhotoPath       string
	IDPhotoBackPath   string
	IDPhotoSelfiePath string
	IsVerified        bool
}

type Election struct {
	ID          int
	Title       string
	Description string
	EndAt       time.Time
	IsActive    bool
}

type Candidate struct {
	ID       int
	FullName string
	Position string
	Platform string
	District string
}

type Flash struct{ Type, Message string }

type CandidateGroup struct {
	Position   string
	Candidates []Candidate
}

type DashboardData struct {
	Resident        *Resident
	ActiveElection  *Election
	CandidateGroups []CandidateGroup
	VotedPositions  map[string]bool
	Flash           *Flash
}

type AdminElection struct {
	ID          int
	Title       string
	Description string
	StartAt     time.Time
	EndAt       time.Time
	IsActive    bool
	TotalVotes  int
}

type AdminStaff struct {
	ID        int
	FirstName string
	LastName  string
	Email     string
	Role      string
	IsActive  bool
	CreatedAt time.Time
}

type AdminResident struct {
	ID         int
	FirstName  string
	MiddleName string
	LastName   string
	Email      string
	District   string
	Address    string
	DOB        time.Time
	IsVerified bool
	CreatedAt  time.Time
}

type AuditLog struct {
	ActionType  string
	Description string
	PerformedBy string
	CreatedAt   time.Time
}

type CandidateResult struct {
	FullName  string
	VoteCount int
	Percent   float64
}

type PositionResult struct {
	Position   string
	Candidates []CandidateResult
}

type PastElectionResult struct {
	ElectionTitle string
	StartAt       time.Time
	EndAt         time.Time
	TotalVotes    int
	Positions     []PositionResult
}

type PastElection struct {
	ID          int
	Title       string
	Description string
	StartAt     time.Time
	EndAt       time.Time
	TotalVotes  int
}

// CandidateWithID includes district for display in admin panel
type CandidateWithID struct {
	ID       int
	FullName string
	Position string
	Platform string
	District string
}

type CandidatePosition struct {
	Position   string
	Candidates []CandidateWithID
}

// AdminDashboardData — now includes PendingElection and PendingCandidates
type AdminDashboardData struct {
	Admin               *SessionUser
	Flash               *Flash
	ActiveElection      *AdminElection
	PendingElection     *AdminElection        // election created but not yet launched
	PendingCandidates   []CandidateWithID     // candidates loaded for pending election
	PastElections       []PastElection
	Staffs              []AdminStaff
	Residents           []AdminResident
	RecentLogs          []AuditLog
	AuditLogs           []AuditLog
	CandidatePositions  []CandidatePosition   // for active OR pending election
	ActiveResults       []PositionResult
	PastElectionResults []PastElectionResult
}

type StaffResident struct {
	ID                int       `json:"id"`
	FirstName         string    `json:"first_name"`
	MiddleName        string    `json:"middle_name"`
	LastName          string    `json:"last_name"`
	Email             string    `json:"email"`
	Gender            string    `json:"gender"`
	DOB               string    `json:"dob"`
	District          string    `json:"district"`
	Address           string    `json:"address"`
	IDPhotoPath       string    `json:"id_photo_path"`
	IDPhotoBackPath   string    `json:"id_photo_back_path"`
	IDPhotoSelfiePath string    `json:"id_photo_selfie_path"`
	IsVerified        bool      `json:"is_verified"`
	CreatedAt         time.Time `json:"created_at"`
}

// ─── Session ──────────────────────────────────────────────────

const sessionCookie = "botohan_session"

type SessionUser struct {
	ID        int
	Role      string
	FirstName string
	LastName  string
	FullName  string
	Email     string
	RoleLabel string
}

func setSession(w http.ResponseWriter, role string, id int) {
	http.SetCookie(w, &http.Cookie{Name: sessionCookie, Value: fmt.Sprintf("%s:%d", role, id),
		Path: "/", HttpOnly: true, MaxAge: 86400 * 7})
}
func clearSession(w http.ResponseWriter) {
	http.SetCookie(w, &http.Cookie{Name: sessionCookie, Value: "", Path: "/", MaxAge: -1})
}
func parseSessionCookie(r *http.Request) (string, int) {
	c, err := r.Cookie(sessionCookie)
	if err != nil { return "", 0 }
	parts := strings.SplitN(c.Value, ":", 2)
	if len(parts) != 2 { return "", 0 }
	var id int; fmt.Sscanf(parts[1], "%d", &id)
	if id <= 0 { return "", 0 }
	return parts[0], id
}

func getSessionUser(r *http.Request) *SessionUser {
	role, id := parseSessionCookie(r)
	if id == 0 { return nil }
	var u SessionUser
	switch role {
	case "resident":
		if err := DB.QueryRow(`SELECT id,first_name,last_name,email,is_verified FROM residents WHERE id=? AND is_verified=1`, id).
			Scan(&u.ID, &u.FirstName, &u.LastName, &u.Email, new(bool)); err != nil { return nil }
		u.Role, u.RoleLabel = "resident", "Resident"
	case "staff":
		if err := DB.QueryRow(`SELECT id,first_name,last_name,email FROM staffs WHERE id=? AND role='staff' AND is_active=1`, id).
			Scan(&u.ID, &u.FirstName, &u.LastName, &u.Email); err != nil { return nil }
		u.Role, u.RoleLabel = "staff", "Staff"; u.FullName = u.FirstName + " " + u.LastName
	case "moderator":
		if err := DB.QueryRow(`SELECT id,first_name,last_name,email FROM staffs WHERE id=? AND role='moderator' AND is_active=1`, id).
			Scan(&u.ID, &u.FirstName, &u.LastName, &u.Email); err != nil { return nil }
		u.Role, u.RoleLabel = "moderator", "Moderator"; u.FullName = u.FirstName + " " + u.LastName
	case "admin":
		if err := DB.QueryRow(`SELECT id,full_name,email FROM admins WHERE id=?`, id).
			Scan(&u.ID, &u.FullName, &u.Email); err != nil { return nil }
		parts := strings.SplitN(u.FullName, " ", 2); u.FirstName = parts[0]
		if len(parts) > 1 { u.LastName = parts[1] }
		u.Role, u.RoleLabel = "admin", "Admin"
	case "candidate":
		var status string
		if err := DB.QueryRow(`SELECT id,first_name,last_name,email,status FROM candidate_applications WHERE id=? AND status='approved'`, id).
			Scan(&u.ID, &u.FirstName, &u.LastName, &u.Email, &status); err != nil { return nil }
		u.Role, u.RoleLabel = "candidate", "Candidate"
		u.FullName = u.FirstName + " " + u.LastName
	default:
		return nil
	}
	return &u
}

func getSessionResident(r *http.Request) *Resident {
	role, id := parseSessionCookie(r)
	if role != "resident" || id == 0 { return nil }
	var res Resident
	if err := DB.QueryRow(`SELECT id,first_name,last_name,email,COALESCE(district,''),is_verified FROM residents WHERE id=? AND is_verified=1`, id).
		Scan(&res.ID, &res.FirstName, &res.LastName, &res.Email, &res.District, &res.IsVerified); err != nil { return nil }
	return &res
}

// ─── Templates ────────────────────────────────────────────────

var templates *template.Template

func loadTemplates() {
	funcs := template.FuncMap{
		"not": func(b bool) bool { return !b },
		"pendingCount": func(s []CandidateWithID) int { return len(s) },
		"countVerified": func(residents []AdminResident) int {
			n := 0
			for _, r := range residents {
				if r.IsVerified { n++ }
			}
			return n
		},
		"countPending": func(residents []AdminResident) int {
			n := 0
			for _, r := range residents {
				if !r.IsVerified { n++ }
			}
			return n
		},
	}
	templates = template.Must(
		template.New("root").Funcs(funcs).ParseGlob("*.html"),
	)
}

func renderTemplate(w http.ResponseWriter, name string, data any) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := templates.ExecuteTemplate(w, name, data); err != nil {
		log.Printf("template error (%s): %v", name, err)
		http.Error(w, "Internal Server Error", 500)
	}
}

// ─── Helpers ─────────────────────────────────────────────────

func jsonOK(w http.ResponseWriter) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]any{"ok": true})
}
func jsonErr(w http.ResponseWriter, msg string) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]any{"ok": false, "error": msg})
}
func setFlash(w http.ResponseWriter, t, msg string) {
	http.SetCookie(w, &http.Cookie{Name: "botohan_flash", Value: t + "|" + msg,
		Path: "/", HttpOnly: true, MaxAge: 30})
}
func getFlash(w http.ResponseWriter, r *http.Request) *Flash {
	c, err := r.Cookie("botohan_flash")
	if err != nil { return nil }
	http.SetCookie(w, &http.Cookie{Name: "botohan_flash", Value: "", Path: "/", MaxAge: -1})
	parts := strings.SplitN(c.Value, "|", 2)
	if len(parts) != 2 { return nil }
	return &Flash{parts[0], parts[1]}
}

// ─── OTP ─────────────────────────────────────────────────────

func generateOTP() (string, error) {
	otp := make([]byte, 6)
	for i := range otp {
		n, err := rand.Int(rand.Reader, big.NewInt(10))
		if err != nil { return "", err }
		otp[i] = '0' + byte(n.Int64())
	}
	return string(otp), nil
}

func sendOTPEmail(toEmail, toName, otp string) error {
	host := getEnv("SMTP_HOST", "smtp.gmail.com"); port := 587
	fmt.Sscanf(getEnv("SMTP_PORT", "587"), "%d", &port)
	user := getEnv("SMTP_USER", "otpsenderotp@gmail.com")
	pass := getEnv("SMTP_PASS", "jmhd wbwt arin zfqk")
	m := gomail.NewMessage()
	m.SetHeader("From", fmt.Sprintf("BotoHan <%s>", getEnv("SMTP_FROM", user)))
	m.SetHeader("To", toEmail)
	m.SetHeader("Subject", "Your BotoHan Verification Code")
	m.SetBody("text/html", fmt.Sprintf(`<div style="font-family:Arial;background:#08090d;padding:40px;color:#e8eaf0">
<h2 style="color:#4fffb0">BotoHan</h2><p>Hi <b>%s</b>,</p>
<p>Your password reset code:</p>
<div style="font-size:40px;font-weight:900;color:#4fffb0;letter-spacing:12px;margin:20px 0">%s</div>
<p style="color:rgba(232,234,240,.5);font-size:13px">Expires in 10 minutes.</p></div>`, toName, otp))
	return gomail.NewDialer(host, port, user, pass).DialAndSend(m)
}

type otpEntry struct{ Code string; ExpiresAt time.Time }
var otpStore = map[string]otpEntry{}

func storeOTP(email, code string) { otpStore[email] = otpEntry{code, time.Now().Add(10 * time.Minute)} }
func verifyOTP(email, code string) bool {
	e, ok := otpStore[email]
	if !ok || time.Now().After(e.ExpiresAt) || e.Code != code { delete(otpStore, email); return false }
	delete(otpStore, email)
	otpStore[email+"_verified"] = otpEntry{"ok", time.Now().Add(15 * time.Minute)}
	return true
}
func isVerifiedForReset(email string) bool {
	e, ok := otpStore[email+"_verified"]; return ok && time.Now().Before(e.ExpiresAt)
}
func clearVerified(email string) { delete(otpStore, email+"_verified") }

// ─── File Upload ─────────────────────────────────────────────

const (
	uploadDir   = "./uploads/ids"
	maxFileSize = 5 << 20
)

func ensureUploadDir() {
	if err := os.MkdirAll(uploadDir, 0750); err != nil { log.Fatalf("could not create upload dir: %v", err) }
}

func saveUploadedPhoto(r *http.Request, fieldName string) (string, error) {
	file, header, err := r.FormFile(fieldName)
	if err != nil { return "", fmt.Errorf("photo '%s' is required", fieldName) }
	defer file.Close()
	allowed := map[string]string{"image/jpeg": ".jpg", "image/png": ".png", "image/webp": ".webp"}
	ext, ok := allowed[header.Header.Get("Content-Type")]
	if !ok { return "", fmt.Errorf("only JPG, PNG, or WEBP images are accepted") }
	if header.Size > maxFileSize { return "", fmt.Errorf("file '%s' exceeds 5MB limit", fieldName) }
	filename := fmt.Sprintf("%d_%s_%s%s", time.Now().UnixNano(), fieldName,
		sanitizeFilename(strings.TrimSuffix(header.Filename, filepath.Ext(header.Filename))), ext)
	dest, err := os.Create(filepath.Join(uploadDir, filename))
	if err != nil { return "", fmt.Errorf("could not save file: %w", err) }
	defer dest.Close()
	io.Copy(dest, file)
	return filename, nil
}

func sanitizeFilename(name string) string {
	var b strings.Builder
	for _, r := range name {
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '-' || r == '_' { b.WriteRune(r) }
	}
	s := b.String(); if s == "" { return "id" }; if len(s) > 40 { return s[:40] }; return s
}

// ─── Handlers ────────────────────────────────────────────────

func handleIndex(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" { http.NotFound(w, r); return }
	renderTemplate(w, "index.html", nil)
}

func handlePublicElectionLive(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	type CandidateLive struct {
		FullName  string  `json:"full_name"`
		Position  string  `json:"position"`
		VoteCount int     `json:"vote_count"`
		Percent   float64 `json:"percent"`
	}
	type PositionLive struct {
		Position   string          `json:"position"`
		Candidates []CandidateLive `json:"candidates"`
	}
	type ElectionLive struct {
		ID         int    `json:"id"`
		Title      string `json:"title"`
		EndAt      string `json:"end_at"`
		TotalVotes int    `json:"total_votes"`
	}

	var elec ElectionLive
	if err := DB.QueryRow(`
		SELECT id, title, DATE_FORMAT(end_at, '%Y-%m-%dT%H:%i:%sZ'),
		       (SELECT COUNT(*) FROM votes WHERE election_id = elections.id)
		FROM elections
		WHERE is_active = 1 AND end_at > NOW()
		ORDER BY created_at DESC LIMIT 1`).
		Scan(&elec.ID, &elec.Title, &elec.EndAt, &elec.TotalVotes); err != nil {
		json.NewEncoder(w).Encode(map[string]any{"active": false})
		return
	}

	rows, err := DB.Query(`
		SELECT c.position, c.full_name, COUNT(v.id)
		FROM candidates c
		LEFT JOIN votes v ON v.candidate_id = c.id AND v.election_id = ?
		WHERE c.election_id = ?
		GROUP BY c.id, c.position, c.full_name
		ORDER BY c.position, COUNT(v.id) DESC`, elec.ID, elec.ID)
	if err != nil {
		log.Printf("public election live error: %v", err)
		json.NewEncoder(w).Encode(map[string]any{"active": false})
		return
	}
	defer rows.Close()

	posMap := map[string]*PositionLive{}
	var posOrder []string
	for rows.Next() {
		var pos, name string
		var votes int
		if rows.Scan(&pos, &name, &votes) == nil {
			if _, ok := posMap[pos]; !ok {
				posMap[pos] = &PositionLive{Position: pos}
				posOrder = append(posOrder, pos)
			}
			pct := 0.0
			if elec.TotalVotes > 0 {
				pct = float64(votes) / float64(elec.TotalVotes) * 100
			}
			posMap[pos].Candidates = append(posMap[pos].Candidates, CandidateLive{
				FullName: name, Position: pos, VoteCount: votes, Percent: pct,
			})
		}
	}

	var positions []PositionLive
	for _, p := range posOrder {
		positions = append(positions, *posMap[p])
	}
	if positions == nil {
		positions = []PositionLive{}
	}

	json.NewEncoder(w).Encode(map[string]any{
		"active":    true,
		"election":  elec,
		"positions": positions,
	})
}

func handleRegisterPage(w http.ResponseWriter, r *http.Request) { renderTemplate(w, "register.html", nil) }

func handleRegisterSubmit(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 3*maxFileSize+2<<20)
	if err := r.ParseMultipartForm(3 * maxFileSize); err != nil {
		http.Error(w, "Request too large.", http.StatusBadRequest); return
	}
	firstName  := strings.TrimSpace(r.FormValue("first_name"))
	middleName := strings.TrimSpace(r.FormValue("middle_name"))
	lastName   := strings.TrimSpace(r.FormValue("last_name"))
	dob        := r.FormValue("dob")
	gender     := r.FormValue("gender")
	district   := strings.TrimSpace(r.FormValue("district"))
	address    := strings.TrimSpace(r.FormValue("address"))
	email      := strings.TrimSpace(r.FormValue("email"))
	password   := r.FormValue("password")
	confirmPw  := r.FormValue("confirm_password")
	if firstName == "" || lastName == "" || dob == "" || gender == "" ||
		district == "" || address == "" || email == "" || password == "" {
		http.Error(w, "All required fields must be filled.", http.StatusBadRequest); return
	}
	if password != confirmPw { http.Error(w, "Passwords do not match.", http.StatusBadRequest); return }
	if len(password) < 8 { http.Error(w, "Password must be at least 8 characters.", http.StatusBadRequest); return }
	var existing int
	DB.QueryRow("SELECT COUNT(*) FROM residents WHERE email=?", email).Scan(&existing)
	if existing > 0 { http.Error(w, "An account with this email already exists.", http.StatusConflict); return }
	idFront, err := saveUploadedPhoto(r, "id_photo")
	if err != nil { http.Error(w, "ID front photo: "+err.Error(), http.StatusBadRequest); return }
	idBack, err := saveUploadedPhoto(r, "id_photo_back")
	if err != nil {
		os.Remove(filepath.Join(uploadDir, idFront))
		http.Error(w, "ID back photo: "+err.Error(), http.StatusBadRequest); return
	}
	idSelfie, err := saveUploadedPhoto(r, "id_photo_selfie")
	if err != nil {
		os.Remove(filepath.Join(uploadDir, idFront)); os.Remove(filepath.Join(uploadDir, idBack))
		http.Error(w, "Selfie with ID: "+err.Error(), http.StatusBadRequest); return
	}
	result, err := DB.Exec(`
		INSERT INTO residents
			(first_name, middle_name, last_name, dob, gender, district, address, email,
			 password_hash, id_photo_path, id_photo_back_path, id_photo_selfie_path,
			 is_verified, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, 0, NOW(), NOW())`,
		firstName, middleName, lastName, dob, gender, district, address, email,
		password, idFront, idBack, idSelfie)
	if err != nil {
		os.Remove(filepath.Join(uploadDir, idFront)); os.Remove(filepath.Join(uploadDir, idBack)); os.Remove(filepath.Join(uploadDir, idSelfie))
		log.Printf("DB insert error: %v", err); http.Error(w, "Internal Server Error", 500); return
	}
	newID, _ := result.LastInsertId()
	log.Printf("✅  Registered ID:%d %s %s District:%s", newID, firstName, lastName, district)
	http.Redirect(w, r, "/login?registered=1", http.StatusSeeOther)
}

func handleLoginPage(w http.ResponseWriter, r *http.Request) {
	role, id := parseSessionCookie(r)
	if id > 0 { http.Redirect(w, r, dashboardForRole(role), http.StatusSeeOther); return }
	renderTemplate(w, "login.html", nil)
}

func dashboardForRole(role string) string {
	switch role {
	case "admin":     return "/admin/dashboard"
	case "staff":     return "/staff/dashboard"
	case "moderator": return "/moderator/dashboard"
	default:          return "/dashboard"
	}
}

func handleLoginSubmit(w http.ResponseWriter, r *http.Request) {
	r.ParseForm()
	email := strings.TrimSpace(r.FormValue("email")); password := r.FormValue("password")
	if email == "" || password == "" { http.Redirect(w, r, "/login?error=invalid", http.StatusSeeOther); return }
	{
		var id int; var pw string; var verified bool
		if err := DB.QueryRow(`SELECT id,password_hash,is_verified FROM residents WHERE email=?`, email).Scan(&id, &pw, &verified); err == nil {
			if pw != password { http.Redirect(w, r, "/login?error=invalid", http.StatusSeeOther); return }
			if !verified { http.Redirect(w, r, "/login?error=unverified", http.StatusSeeOther); return }
			setSession(w, "resident", id); http.Redirect(w, r, "/dashboard", http.StatusSeeOther); return
		} else if err != sql.ErrNoRows { http.Redirect(w, r, "/login?error=server", http.StatusSeeOther); return }
	}
	{
		var id int; var pw, role string; var active bool
		if err := DB.QueryRow(`SELECT id,password_hash,role,is_active FROM staffs WHERE email=?`, email).Scan(&id, &pw, &role, &active); err == nil {
			if pw != password { http.Redirect(w, r, "/login?error=invalid", http.StatusSeeOther); return }
			if !active { http.Redirect(w, r, "/login?error=unverified", http.StatusSeeOther); return }
			setSession(w, role, id)
			http.Redirect(w, r, dashboardForRole(role), http.StatusSeeOther); return
		} else if err != sql.ErrNoRows { http.Redirect(w, r, "/login?error=server", http.StatusSeeOther); return }
	}
	{
		var id int; var pw string
		if err := DB.QueryRow(`SELECT id,password_hash FROM admins WHERE email=?`, email).Scan(&id, &pw); err == nil {
			if pw != password { http.Redirect(w, r, "/login?error=invalid", http.StatusSeeOther); return }
			setSession(w, "admin", id); http.Redirect(w, r, "/admin/dashboard", http.StatusSeeOther); return
		} else if err != sql.ErrNoRows { http.Redirect(w, r, "/login?error=server", http.StatusSeeOther); return }
	}
	// ── Candidate applications ──
	{
		var id int; var pw, status string
		if err := DB.QueryRow(
			`SELECT id, password, status FROM candidate_applications WHERE email=?`, email,
		).Scan(&id, &pw, &status); err == nil {
			if pw != password { http.Redirect(w, r, "/login?error=invalid", http.StatusSeeOther); return }
			if status == "pending"  { http.Redirect(w, r, "/login?error=candidate_pending",  http.StatusSeeOther); return }
			if status == "rejected" { http.Redirect(w, r, "/login?error=candidate_rejected", http.StatusSeeOther); return }
			setSession(w, "candidate", id); http.Redirect(w, r, "/dashboard", http.StatusSeeOther); return
		} else if err != sql.ErrNoRows { http.Redirect(w, r, "/login?error=server", http.StatusSeeOther); return }
	}
	http.Redirect(w, r, "/login?error=notfound", http.StatusSeeOther)
}

func handleLogout(w http.ResponseWriter, r *http.Request) {
	clearSession(w); http.Redirect(w, r, "/login", http.StatusSeeOther)
}

func handleDashboard(w http.ResponseWriter, r *http.Request) {
	res := getSessionResident(r)
	if res == nil { http.Redirect(w, r, "/login", http.StatusSeeOther); return }

	data := DashboardData{
		Resident:       res,
		Flash:          getFlash(w, r),
		VotedPositions: map[string]bool{},
	}

	var elec Election
	if err := DB.QueryRow(`SELECT id,title,COALESCE(description,''),end_at,is_active FROM elections WHERE is_active=1 AND end_at>NOW() ORDER BY created_at DESC LIMIT 1`).
		Scan(&elec.ID, &elec.Title, &elec.Description, &elec.EndAt, &elec.IsActive); err == nil {
		data.ActiveElection = &elec

		rows, err := DB.Query(`
			SELECT id, full_name, COALESCE(position,''), COALESCE(platform,''), COALESCE(district,'')
			FROM candidates
			WHERE election_id = ?
			  AND (
			        LOWER(position) NOT LIKE '%councilor%'
			        OR COALESCE(district,'') = ''
			        OR COALESCE(district,'') = ?
			      )
			ORDER BY
			  CASE LOWER(position)
			    WHEN 'mayor'      THEN 1
			    WHEN 'vice mayor' THEN 2
			    ELSE 3
			  END,
			  full_name`, elec.ID, res.District)
		if err == nil {
			posMap := map[string]*CandidateGroup{}
			var posOrder []string
			for rows.Next() {
				var c Candidate
				if rows.Scan(&c.ID, &c.FullName, &c.Position, &c.Platform, &c.District) == nil {
					if _, ok := posMap[c.Position]; !ok {
						posMap[c.Position] = &CandidateGroup{Position: c.Position}
						posOrder = append(posOrder, c.Position)
					}
					posMap[c.Position].Candidates = append(posMap[c.Position].Candidates, c)
				}
			}
			rows.Close()
			for _, p := range posOrder {
				data.CandidateGroups = append(data.CandidateGroups, *posMap[p])
			}
		}

		vRows, err := DB.Query(`
			SELECT COALESCE(c.position,'')
			FROM votes v
			JOIN candidates c ON c.id = v.candidate_id
			WHERE v.election_id = ? AND v.resident_id = ?`, elec.ID, res.ID)
		if err == nil {
			for vRows.Next() {
				var pos string
				if vRows.Scan(&pos) == nil { data.VotedPositions[pos] = true }
			}
			vRows.Close()
		}
	}

	renderTemplate(w, "dashboard.html", data)
}

func handleVote(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost { http.Error(w, "Method Not Allowed", 405); return }
	res := getSessionResident(r)
	if res == nil { http.Redirect(w, r, "/login", http.StatusSeeOther); return }
	r.ParseForm()

	var electionID, candidateID int
	fmt.Sscanf(r.FormValue("election_id"), "%d", &electionID)
	fmt.Sscanf(r.FormValue("candidate_id"), "%d", &candidateID)
	if electionID == 0 || candidateID == 0 {
		setFlash(w, "error", "Invalid vote."); http.Redirect(w, r, "/dashboard", http.StatusSeeOther); return
	}

	var active int
	DB.QueryRow(`SELECT COUNT(*) FROM elections WHERE id=? AND is_active=1 AND end_at>NOW()`, electionID).Scan(&active)
	if active == 0 {
		setFlash(w, "error", "Election is no longer active."); http.Redirect(w, r, "/dashboard", http.StatusSeeOther); return
	}

	var position, candidateDistrict string
	if err := DB.QueryRow(`SELECT COALESCE(position,''), COALESCE(district,'') FROM candidates WHERE id=? AND election_id=?`, candidateID, electionID).
		Scan(&position, &candidateDistrict); err != nil {
		setFlash(w, "error", "Candidate not found."); http.Redirect(w, r, "/dashboard", http.StatusSeeOther); return
	}

	if strings.Contains(strings.ToLower(position), "councilor") && candidateDistrict != "" && candidateDistrict != res.District {
		setFlash(w, "error", "You can only vote for councilors in your own district."); http.Redirect(w, r, "/dashboard", http.StatusSeeOther); return
	}

	var alreadyForPosition int
	DB.QueryRow(`
		SELECT COUNT(*) FROM votes v
		JOIN candidates c ON c.id = v.candidate_id
		WHERE v.election_id=? AND v.resident_id=? AND c.position=?`,
		electionID, res.ID, position).Scan(&alreadyForPosition)
	if alreadyForPosition > 0 {
		setFlash(w, "error", "You have already voted for "+position+"."); http.Redirect(w, r, "/dashboard", http.StatusSeeOther); return
	}

	if _, err := DB.Exec(`INSERT INTO votes (election_id,resident_id,candidate_id,cast_at) VALUES (?,?,?,NOW())`, electionID, res.ID, candidateID); err != nil {
		setFlash(w, "error", "Something went wrong."); http.Redirect(w, r, "/dashboard", http.StatusSeeOther); return
	}
	setFlash(w, "success", "Your vote for "+position+" has been cast. Thank you!"); http.Redirect(w, r, "/dashboard", http.StatusSeeOther)
}

// ─── Staff Dashboard ──────────────────────────────────────────

func handleStaffDashboard(w http.ResponseWriter, r *http.Request) {
	user := getSessionUser(r)
	if user == nil || user.Role != "staff" {
		http.Redirect(w, r, "/login", http.StatusSeeOther); return
	}
	renderTemplate(w, "staff.html", user)
}

func handleModeratorDashboard(w http.ResponseWriter, r *http.Request) {
	user := getSessionUser(r)
	if user == nil || user.Role != "moderator" {
		http.Redirect(w, r, "/login", http.StatusSeeOther); return
	}
	renderTemplate(w, "moderator.html", user)
}

func handleStaffResidents(w http.ResponseWriter, r *http.Request) {
	user := getSessionUser(r)
	if user == nil || (user.Role != "staff" && user.Role != "moderator") {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]any{"ok": false, "error": "unauthorized"}); return
	}
	rows, err := DB.Query(`
		SELECT id, first_name, COALESCE(middle_name,''), last_name, email,
		       COALESCE(gender,''), COALESCE(DATE_FORMAT(dob,'%Y-%m-%d'),''),
		       COALESCE(district,''), COALESCE(address,''),
		       COALESCE(id_photo_path,''), COALESCE(id_photo_back_path,''),
		       COALESCE(id_photo_selfie_path,''), is_verified, created_at
		FROM residents ORDER BY is_verified ASC, created_at DESC`)
	if err != nil {
		log.Printf("staff residents query error: %v", err)
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]any{"ok": false, "error": "database error"}); return
	}
	defer rows.Close()
	var residents []StaffResident
	for rows.Next() {
		var res StaffResident
		if err := rows.Scan(&res.ID, &res.FirstName, &res.MiddleName, &res.LastName,
			&res.Email, &res.Gender, &res.DOB, &res.District, &res.Address,
			&res.IDPhotoPath, &res.IDPhotoBackPath, &res.IDPhotoSelfiePath,
			&res.IsVerified, &res.CreatedAt); err == nil {
			residents = append(residents, res)
		}
	}
	if residents == nil { residents = []StaffResident{} }
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]any{"ok": true, "residents": residents})
}

func handleStaffVerify(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost { jsonErr(w, "Method not allowed"); return }
	user := getSessionUser(r)
	if user == nil || (user.Role != "staff" && user.Role != "moderator") { jsonErr(w, "Unauthorized"); return }
	r.ParseForm()
	var residentID int
	fmt.Sscanf(r.FormValue("resident_id"), "%d", &residentID)
	action := r.FormValue("action")
	note   := strings.TrimSpace(r.FormValue("note"))
	if residentID == 0 { jsonErr(w, "Invalid resident ID"); return }
	if action != "approve" && action != "reject" { jsonErr(w, "Invalid action"); return }
	var firstName, lastName string
	if err := DB.QueryRow(`SELECT first_name, last_name FROM residents WHERE id=?`, residentID).
		Scan(&firstName, &lastName); err != nil { jsonErr(w, "Resident not found"); return }
	fullResidentName := firstName + " " + lastName
	verified := action == "approve"
	if _, err := DB.Exec(`UPDATE residents SET is_verified=?, updated_at=NOW() WHERE id=?`, verified, residentID); err != nil {
		log.Printf("staff verify update error: %v", err); jsonErr(w, "Database error"); return
	}
	var desc string
	if action == "approve" { desc = "Approved ID for: " + fullResidentName } else { desc = "Rejected ID for: " + fullResidentName }
	if note != "" { desc += " — Note: " + note }
	staffFullName := user.FirstName + " " + user.LastName
	if _, err := DB.Exec(`INSERT INTO audit_logs (performed_by,actor_role,action_type,description,target_table,created_at) VALUES (?,?,?,?,?,NOW())`,
		staffFullName, user.Role, action, desc, "residents"); err != nil {
		log.Printf("staff audit log error: %v", err)
	}
	log.Printf("✅  Staff %s %sd resident %d (%s)", staffFullName, action, residentID, fullResidentName)
	jsonOK(w)
}

// ─── Admin Dashboard ──────────────────────────────────────────

func handleAdminDashboard(w http.ResponseWriter, r *http.Request) {
	user := getSessionUser(r)
	if user == nil || user.Role != "admin" { http.Redirect(w, r, "/login", http.StatusSeeOther); return }
	data := &AdminDashboardData{Admin: user, Flash: getFlash(w, r)}

	// 1. Active election (is_active=1 and not expired)
	var elec AdminElection
	if err := DB.QueryRow(`SELECT id,title,COALESCE(description,''),start_at,end_at,is_active FROM elections WHERE is_active=1 AND end_at>NOW() ORDER BY created_at DESC LIMIT 1`).
		Scan(&elec.ID, &elec.Title, &elec.Description, &elec.StartAt, &elec.EndAt, &elec.IsActive); err == nil {
		DB.QueryRow(`SELECT COUNT(*) FROM votes WHERE election_id=?`, elec.ID).Scan(&elec.TotalVotes)
		data.ActiveElection = &elec
	}

	// 2. Pending election (is_active=0 and not yet ended)
	if data.ActiveElection == nil {
		var pending AdminElection
		if err := DB.QueryRow(`SELECT id,title,COALESCE(description,''),start_at,end_at,is_active FROM elections WHERE is_active=0 AND end_at>NOW() ORDER BY created_at DESC LIMIT 1`).
			Scan(&pending.ID, &pending.Title, &pending.Description, &pending.StartAt, &pending.EndAt, &pending.IsActive); err == nil {
			data.PendingElection = &pending
			if rows, err := DB.Query(`SELECT id,full_name,COALESCE(position,''),COALESCE(platform,''),COALESCE(district,'') FROM candidates WHERE election_id=? ORDER BY position,full_name`, pending.ID); err == nil {
				defer rows.Close()
				for rows.Next() {
					var c CandidateWithID
					if rows.Scan(&c.ID, &c.FullName, &c.Position, &c.Platform, &c.District) == nil {
						data.PendingCandidates = append(data.PendingCandidates, c)
					}
				}
			}
		}
	}

	// 3. Past elections
	if rows, err := DB.Query(`SELECT id,title,COALESCE(description,''),start_at,end_at,(SELECT COUNT(*) FROM votes WHERE election_id=elections.id) FROM elections WHERE is_active=0 AND end_at<=NOW() ORDER BY end_at DESC`); err == nil {
		defer rows.Close()
		for rows.Next() {
			var pe PastElection
			if rows.Scan(&pe.ID, &pe.Title, &pe.Description, &pe.StartAt, &pe.EndAt, &pe.TotalVotes) == nil {
				data.PastElections = append(data.PastElections, pe)
			}
		}
	}

	// 4. Staff list
	if rows, err := DB.Query(`SELECT id,first_name,last_name,email,role,is_active,created_at FROM staffs ORDER BY created_at DESC`); err == nil {
		defer rows.Close()
		for rows.Next() {
			var s AdminStaff
			if rows.Scan(&s.ID, &s.FirstName, &s.LastName, &s.Email, &s.Role, &s.IsActive, &s.CreatedAt) == nil { data.Staffs = append(data.Staffs, s) }
		}
	}

	// 5. Residents
	if rows, err := DB.Query(`SELECT id,first_name,COALESCE(middle_name,''),last_name,email,COALESCE(district,''),COALESCE(address,''),dob,is_verified,created_at FROM residents ORDER BY created_at DESC`); err == nil {
		defer rows.Close()
		for rows.Next() {
			var res AdminResident
			if rows.Scan(&res.ID, &res.FirstName, &res.MiddleName, &res.LastName, &res.Email, &res.District, &res.Address, &res.DOB, &res.IsVerified, &res.CreatedAt) == nil {
				data.Residents = append(data.Residents, res)
			}
		}
	}

	// 6. Recent logs
	if rows, err := DB.Query(`SELECT action_type,description,performed_by,created_at FROM audit_logs ORDER BY created_at DESC LIMIT 10`); err == nil {
		defer rows.Close()
		for rows.Next() {
			var l AuditLog
			if rows.Scan(&l.ActionType, &l.Description, &l.PerformedBy, &l.CreatedAt) == nil { data.RecentLogs = append(data.RecentLogs, l) }
		}
	}

	// 7. All audit logs
	if rows, err := DB.Query(`SELECT action_type,description,performed_by,created_at FROM audit_logs ORDER BY created_at DESC`); err == nil {
		defer rows.Close()
		for rows.Next() {
			var l AuditLog
			if rows.Scan(&l.ActionType, &l.Description, &l.PerformedBy, &l.CreatedAt) == nil { data.AuditLogs = append(data.AuditLogs, l) }
		}
	}

	// 8. Candidate positions (for active OR pending election)
	electionIDForCandidates := 0
	if data.ActiveElection != nil { electionIDForCandidates = data.ActiveElection.ID }
	if electionIDForCandidates == 0 && data.PendingElection != nil { electionIDForCandidates = data.PendingElection.ID }

	if electionIDForCandidates > 0 {
		if rows, err := DB.Query(`SELECT id,full_name,COALESCE(position,''),COALESCE(platform,''),COALESCE(district,'') FROM candidates WHERE election_id=? ORDER BY CASE LOWER(position) WHEN 'mayor' THEN 1 WHEN 'vice mayor' THEN 2 ELSE 3 END, district, full_name`, electionIDForCandidates); err == nil {
			defer rows.Close()
			posMap := map[string]*CandidatePosition{}; var posOrder []string
			for rows.Next() {
				var c CandidateWithID
				if rows.Scan(&c.ID, &c.FullName, &c.Position, &c.Platform, &c.District) == nil {
					groupKey := c.Position
					if strings.EqualFold(c.Position, "Councilor") && c.District != "" {
						groupKey = "Councilor — District " + c.District
					}
					if _, ok := posMap[groupKey]; !ok {
						posMap[groupKey] = &CandidatePosition{Position: groupKey}
						posOrder = append(posOrder, groupKey)
					}
					posMap[groupKey].Candidates = append(posMap[groupKey].Candidates, c)
				}
			}
			for _, p := range posOrder { data.CandidatePositions = append(data.CandidatePositions, *posMap[p]) }
		}
	}

	// 9. Live results for active election
	if data.ActiveElection != nil {
		if rows, err := DB.Query(`SELECT c.position,c.full_name,COUNT(v.id) FROM candidates c LEFT JOIN votes v ON v.candidate_id=c.id AND v.election_id=? WHERE c.election_id=? GROUP BY c.id,c.position,c.full_name ORDER BY c.position,COUNT(v.id) DESC`, data.ActiveElection.ID, data.ActiveElection.ID); err == nil {
			defer rows.Close()
			posResMap := map[string]*PositionResult{}; var posResOrder []string
			for rows.Next() {
				var pos, name string; var votes int
				if rows.Scan(&pos, &name, &votes) == nil {
					if _, ok := posResMap[pos]; !ok { posResMap[pos] = &PositionResult{Position: pos}; posResOrder = append(posResOrder, pos) }
					posResMap[pos].Candidates = append(posResMap[pos].Candidates, CandidateResult{FullName: name, VoteCount: votes})
				}
			}
			total := data.ActiveElection.TotalVotes
			for _, pos := range posResOrder {
				pr := posResMap[pos]
				for i := range pr.Candidates { if total > 0 { pr.Candidates[i].Percent = float64(pr.Candidates[i].VoteCount) / float64(total) * 100 } }
				data.ActiveResults = append(data.ActiveResults, *pr)
			}
		}
	}

	// 10. Past election results
	if rows, err := DB.Query(`SELECT id,title,start_at,end_at,(SELECT COUNT(*) FROM votes WHERE election_id=elections.id) FROM elections WHERE is_active=0 AND end_at<=NOW() ORDER BY end_at DESC`); err == nil {
		defer rows.Close()
		for rows.Next() {
			var per PastElectionResult; var elecID int
			if rows.Scan(&elecID, &per.ElectionTitle, &per.StartAt, &per.EndAt, &per.TotalVotes) == nil {
				if pRows, err := DB.Query(`SELECT c.position,c.full_name,COUNT(v.id) FROM candidates c LEFT JOIN votes v ON v.candidate_id=c.id AND v.election_id=? WHERE c.election_id=? GROUP BY c.id,c.position,c.full_name ORDER BY c.position,COUNT(v.id) DESC`, elecID, elecID); err == nil {
					posMap := map[string]*PositionResult{}; var posOrder []string
					for pRows.Next() {
						var pos, name string; var votes int
						if pRows.Scan(&pos, &name, &votes) == nil {
							if _, ok := posMap[pos]; !ok { posMap[pos] = &PositionResult{Position: pos}; posOrder = append(posOrder, pos) }
							pct := 0.0; if per.TotalVotes > 0 { pct = float64(votes) / float64(per.TotalVotes) * 100 }
							posMap[pos].Candidates = append(posMap[pos].Candidates, CandidateResult{FullName: name, VoteCount: votes, Percent: pct})
						}
					}
					pRows.Close()
					for _, p := range posOrder { per.Positions = append(per.Positions, *posMap[p]) }
				}
				data.PastElectionResults = append(data.PastElectionResults, per)
			}
		}
	}

	renderTemplate(w, "admin.html", data)
}

// ─── Admin: Staff ─────────────────────────────────────────────

func handleAdminStaffCreate(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost { http.Error(w, "Method Not Allowed", 405); return }
	user := getSessionUser(r)
	if user == nil || user.Role != "admin" { http.Redirect(w, r, "/login", http.StatusSeeOther); return }
	r.ParseForm()
	first    := strings.TrimSpace(r.FormValue("first_name"))
	last     := strings.TrimSpace(r.FormValue("last_name"))
	email    := strings.TrimSpace(r.FormValue("email"))
	password := r.FormValue("password")
	role     := r.FormValue("role")
	if first == "" || last == "" || email == "" || password == "" {
		setFlash(w, "error", "All fields are required.")
		http.Redirect(w, r, "/admin/dashboard", http.StatusSeeOther); return
	}
	if role != "staff" && role != "moderator" { role = "staff" }
	if _, err := DB.Exec(
		`INSERT INTO staffs (first_name,last_name,email,password_hash,role,is_active,created_by,created_at) VALUES (?,?,?,?,?,1,?,NOW())`,
		first, last, email, password, role, user.ID,
	); err != nil {
		log.Printf("staff create error: %v", err)
		setFlash(w, "error", "Could not add member. Email may already exist.")
	} else {
		insertAuditLog(user.FullName, "create", "Added staff: "+first+" "+last, "staffs")
		setFlash(w, "success", "Staff member added.")
	}
	http.Redirect(w, r, "/admin/dashboard", http.StatusSeeOther)
}

func handleAdminStaffUpdate(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost { http.Error(w, "Method Not Allowed", 405); return }
	user := getSessionUser(r)
	if user == nil || user.Role != "admin" { http.Redirect(w, r, "/login", http.StatusSeeOther); return }
	r.ParseForm()
	var id int; fmt.Sscanf(r.FormValue("staff_id"), "%d", &id)
	first    := strings.TrimSpace(r.FormValue("first_name"))
	last     := strings.TrimSpace(r.FormValue("last_name"))
	email    := strings.TrimSpace(r.FormValue("email"))
	role     := r.FormValue("role")
	isActive := r.FormValue("is_active") == "1"
	if id == 0 || first == "" || last == "" || email == "" {
		setFlash(w, "error", "Invalid data."); http.Redirect(w, r, "/admin/dashboard", http.StatusSeeOther); return
	}
	if role != "staff" && role != "moderator" { role = "staff" }
	if _, err := DB.Exec(`UPDATE staffs SET first_name=?,last_name=?,email=?,role=?,is_active=? WHERE id=?`,
		first, last, email, role, isActive, id); err != nil {
		setFlash(w, "error", "Update failed.")
	} else {
		insertAuditLog(user.FullName, "update", "Updated staff: "+first+" "+last, "staffs")
		setFlash(w, "success", "Member updated.")
	}
	http.Redirect(w, r, "/admin/dashboard", http.StatusSeeOther)
}

func handleAdminStaffDelete(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost { http.Error(w, "Method Not Allowed", 405); return }
	user := getSessionUser(r)
	if user == nil || user.Role != "admin" { http.Redirect(w, r, "/login", http.StatusSeeOther); return }
	r.ParseForm()
	var id int; fmt.Sscanf(r.FormValue("id"), "%d", &id)
	if id == 0 { setFlash(w, "error", "Invalid ID."); http.Redirect(w, r, "/admin/dashboard", http.StatusSeeOther); return }
	var name string; DB.QueryRow(`SELECT CONCAT(first_name,' ',last_name) FROM staffs WHERE id=?`, id).Scan(&name)
	if _, err := DB.Exec(`DELETE FROM staffs WHERE id=?`, id); err != nil {
		setFlash(w, "error", "Delete failed.")
	} else {
		insertAuditLog(user.FullName, "delete", "Deleted staff: "+name, "staffs")
		setFlash(w, "success", "Member deleted.")
	}
	http.Redirect(w, r, "/admin/dashboard", http.StatusSeeOther)
}

// ─── Admin: Elections ─────────────────────────────────────────

func handleAdminElectionCreate(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost { http.Error(w, "Method Not Allowed", 405); return }
	user := getSessionUser(r)
	if user == nil || user.Role != "admin" { http.Redirect(w, r, "/login", http.StatusSeeOther); return }
	r.ParseForm()
	title       := strings.TrimSpace(r.FormValue("title"))
	description := strings.TrimSpace(r.FormValue("description"))
	startAt     := r.FormValue("start_at")
	endAt       := r.FormValue("end_at")
	if title == "" || startAt == "" || endAt == "" {
		setFlash(w, "error", "Title, start, and end date are required.")
		http.Redirect(w, r, "/admin/dashboard", http.StatusSeeOther); return
	}
	if _, err := DB.Exec(`INSERT INTO elections (title,description,start_at,end_at,is_active,created_by,created_at) VALUES (?,?,?,?,0,?,NOW())`,
		title, description, startAt, endAt, user.ID); err != nil {
		log.Printf("election create error: %v", err); setFlash(w, "error", "Could not create election.")
	} else {
		insertAuditLog(user.FullName, "create", "Created pending election: "+title, "elections")
		setFlash(w, "success", "Election created. Now add your candidates, then launch when ready.")
	}
	http.Redirect(w, r, "/admin/dashboard", http.StatusSeeOther)
}

func handleAdminElectionLaunch(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost { http.Error(w, "Method Not Allowed", 405); return }
	user := getSessionUser(r)
	if user == nil || user.Role != "admin" { http.Redirect(w, r, "/login", http.StatusSeeOther); return }
	r.ParseForm()
	var id int; fmt.Sscanf(r.FormValue("election_id"), "%d", &id)
	if id == 0 { setFlash(w, "error", "Invalid election."); http.Redirect(w, r, "/admin/dashboard", http.StatusSeeOther); return }
	var title string; DB.QueryRow(`SELECT title FROM elections WHERE id=? AND is_active=0`, id).Scan(&title)
	if title == "" { setFlash(w, "error", "Pending election not found."); http.Redirect(w, r, "/admin/dashboard", http.StatusSeeOther); return }
	DB.Exec(`UPDATE elections SET is_active=0 WHERE is_active=1`)
	if _, err := DB.Exec(`UPDATE elections SET is_active=1 WHERE id=?`, id); err != nil {
		setFlash(w, "error", "Could not launch election.")
	} else {
		insertAuditLog(user.FullName, "update", "Launched election: "+title, "elections")
		setFlash(w, "success", "Election is now live! 🗳️")
	}
	http.Redirect(w, r, "/admin/dashboard", http.StatusSeeOther)
}

func handleAdminElectionCancel(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost { http.Error(w, "Method Not Allowed", 405); return }
	user := getSessionUser(r)
	if user == nil || user.Role != "admin" { http.Redirect(w, r, "/login", http.StatusSeeOther); return }
	r.ParseForm()
	var id int; fmt.Sscanf(r.FormValue("election_id"), "%d", &id)
	if id == 0 { setFlash(w, "error", "Invalid election."); http.Redirect(w, r, "/admin/dashboard", http.StatusSeeOther); return }
	var title string; DB.QueryRow(`SELECT title FROM elections WHERE id=? AND is_active=0`, id).Scan(&title)
	if title == "" { setFlash(w, "error", "Pending election not found."); http.Redirect(w, r, "/admin/dashboard", http.StatusSeeOther); return }
	DB.Exec(`DELETE FROM candidates WHERE election_id=?`, id)
	if _, err := DB.Exec(`DELETE FROM elections WHERE id=? AND is_active=0`, id); err != nil {
		setFlash(w, "error", "Could not cancel election.")
	} else {
		insertAuditLog(user.FullName, "delete", "Cancelled pending election: "+title, "elections")
		setFlash(w, "success", "Election cancelled and removed.")
	}
	http.Redirect(w, r, "/admin/dashboard", http.StatusSeeOther)
}

func handleAdminElectionEnd(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost { http.Error(w, "Method Not Allowed", 405); return }
	user := getSessionUser(r)
	if user == nil || user.Role != "admin" { http.Redirect(w, r, "/login", http.StatusSeeOther); return }
	r.ParseForm()
	var id int; fmt.Sscanf(r.FormValue("election_id"), "%d", &id)
	if id == 0 { setFlash(w, "error", "Invalid election."); http.Redirect(w, r, "/admin/dashboard", http.StatusSeeOther); return }
	var title string; DB.QueryRow(`SELECT title FROM elections WHERE id=?`, id).Scan(&title)
	if _, err := DB.Exec(`UPDATE elections SET is_active=0,end_at=NOW() WHERE id=?`, id); err != nil {
		setFlash(w, "error", "Could not end election.")
	} else {
		insertAuditLog(user.FullName, "update", "Ended election: "+title, "elections")
		setFlash(w, "success", "Election ended.")
	}
	http.Redirect(w, r, "/admin/dashboard", http.StatusSeeOther)
}

// ─── Admin: Candidates ────────────────────────────────────────

func handleAdminCandidateCreate(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost { http.Error(w, "Method Not Allowed", 405); return }
	user := getSessionUser(r)
	if user == nil || user.Role != "admin" { http.Redirect(w, r, "/login", http.StatusSeeOther); return }
	r.ParseForm()
	var electionID int; fmt.Sscanf(r.FormValue("election_id"), "%d", &electionID)
	fullName := strings.TrimSpace(r.FormValue("full_name"))
	position := strings.TrimSpace(r.FormValue("position"))
	platform := strings.TrimSpace(r.FormValue("platform"))
	district := strings.TrimSpace(r.FormValue("district"))

	if electionID == 0 || fullName == "" || position == "" {
		setFlash(w, "error", "Name and position are required.")
		http.Redirect(w, r, "/admin/dashboard", http.StatusSeeOther); return
	}

	validPositions := map[string]bool{"Mayor": true, "Vice Mayor": true, "Councilor": true}
	if !validPositions[position] {
		setFlash(w, "error", "Invalid position selected.")
		http.Redirect(w, r, "/admin/dashboard", http.StatusSeeOther); return
	}

	if position != "Councilor" { district = "" }

	var count int
	DB.QueryRow(`SELECT COUNT(*) FROM elections WHERE id=? AND end_at>NOW()`, electionID).Scan(&count)
	if count == 0 {
		setFlash(w, "error", "Election not found or already ended.")
		http.Redirect(w, r, "/admin/dashboard", http.StatusSeeOther); return
	}

	if _, err := DB.Exec(`INSERT INTO candidates (election_id,full_name,position,platform,district) VALUES (?,?,?,?,?)`,
		electionID, fullName, position, platform, district); err != nil {
		setFlash(w, "error", "Could not add candidate.")
	} else {
		desc := "Added candidate: " + fullName + " (" + position
		if district != "" { desc += " - District " + district }
		desc += ")"
		insertAuditLog(user.FullName, "create", desc, "candidates")
		setFlash(w, "success", "Candidate added.")
	}
	http.Redirect(w, r, "/admin/dashboard", http.StatusSeeOther)
}

func handleAdminCandidateUpdate(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost { http.Error(w, "Method Not Allowed", 405); return }
	user := getSessionUser(r)
	if user == nil || user.Role != "admin" { http.Redirect(w, r, "/login", http.StatusSeeOther); return }
	r.ParseForm()
	var id int; fmt.Sscanf(r.FormValue("candidate_id"), "%d", &id)
	fullName := strings.TrimSpace(r.FormValue("full_name"))
	position := strings.TrimSpace(r.FormValue("position"))
	platform := strings.TrimSpace(r.FormValue("platform"))
	district := strings.TrimSpace(r.FormValue("district"))
	if id == 0 || fullName == "" {
		setFlash(w, "error", "Invalid data.")
		http.Redirect(w, r, "/admin/dashboard", http.StatusSeeOther); return
	}
	if position != "Councilor" { district = "" }

	if _, err := DB.Exec(`UPDATE candidates SET full_name=?,position=?,platform=?,district=? WHERE id=?`,
		fullName, position, platform, district, id); err != nil {
		setFlash(w, "error", "Update failed.")
	} else {
		insertAuditLog(user.FullName, "update", "Updated candidate: "+fullName, "candidates")
		setFlash(w, "success", "Candidate updated.")
	}
	http.Redirect(w, r, "/admin/dashboard", http.StatusSeeOther)
}

func handleAdminCandidateDelete(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost { http.Error(w, "Method Not Allowed", 405); return }
	user := getSessionUser(r)
	if user == nil || user.Role != "admin" { http.Redirect(w, r, "/login", http.StatusSeeOther); return }
	r.ParseForm()
	var id int; fmt.Sscanf(r.FormValue("id"), "%d", &id)
	if id == 0 { setFlash(w, "error", "Invalid ID."); http.Redirect(w, r, "/admin/dashboard", http.StatusSeeOther); return }
	var name string; DB.QueryRow(`SELECT full_name FROM candidates WHERE id=?`, id).Scan(&name)
	if _, err := DB.Exec(`DELETE FROM candidates WHERE id=?`, id); err != nil {
		setFlash(w, "error", "Delete failed.")
	} else {
		insertAuditLog(user.FullName, "delete", "Deleted candidate: "+name, "candidates")
		setFlash(w, "success", "Candidate deleted.")
	}
	http.Redirect(w, r, "/admin/dashboard", http.StatusSeeOther)
}

func insertAuditLog(performedBy, actionType, description, targetTable string) {
	if _, err := DB.Exec(`INSERT INTO audit_logs (performed_by,actor_role,action_type,description,target_table,created_at) VALUES (?,?,?,?,?,NOW())`,
		performedBy, "admin", actionType, description, targetTable); err != nil {
		log.Printf("audit log error: %v", err)
	}
}

// ─── Forgot Password ──────────────────────────────────────────

func handleForgotPasswordPage(w http.ResponseWriter, r *http.Request) { renderTemplate(w, "forgot-password.html", nil) }

func handleSendOTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost { jsonErr(w, "Method not allowed"); return }
	r.ParseForm()
	email := strings.ToLower(strings.TrimSpace(r.FormValue("email")))
	if email == "" { jsonErr(w, "Email is required."); return }
	var firstName string
	if err := DB.QueryRow(`SELECT first_name FROM residents WHERE email=?`, email).Scan(&firstName); err == sql.ErrNoRows {
		jsonErr(w, "No account found with that email."); return
	} else if err != nil { jsonErr(w, "Something went wrong."); return }
	otp, err := generateOTP(); if err != nil { jsonErr(w, "Could not generate code."); return }
	storeOTP(email, otp)
	if err := sendOTPEmail(email, firstName, otp); err != nil {
		log.Printf("email error: %v", err); jsonErr(w, "Could not send email."); return
	}
	jsonOK(w)
}

func handleVerifyOTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost { jsonErr(w, "Method not allowed"); return }
	r.ParseForm()
	email := strings.ToLower(strings.TrimSpace(r.FormValue("email")))
	otp   := strings.TrimSpace(r.FormValue("otp"))
	if email == "" || otp == "" { jsonErr(w, "Email and code are required."); return }
	if len(otp) != 6 { jsonErr(w, "Enter the full 6-digit code."); return }
	if !verifyOTP(email, otp) { jsonErr(w, "Invalid or expired code."); return }
	jsonOK(w)
}

func handleResetPassword(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost { jsonErr(w, "Method not allowed"); return }
	r.ParseForm()
	email := strings.ToLower(strings.TrimSpace(r.FormValue("email")))
	newPw := r.FormValue("new_password")
	if email == "" || newPw == "" { jsonErr(w, "Email and password are required."); return }
	if len(newPw) < 8 { jsonErr(w, "Password must be at least 8 characters."); return }
	if !isVerifiedForReset(email) { jsonErr(w, "Session expired. Please start over."); return }
	result, err := DB.Exec(`UPDATE residents SET password_hash=?,updated_at=NOW() WHERE email=?`, newPw, email)
	if err != nil { jsonErr(w, "Could not update password."); return }
	if rows, _ := result.RowsAffected(); rows == 0 { jsonErr(w, "Account not found."); return }
	clearVerified(email); jsonOK(w)
}

// ─── Moderator API ────────────────────────────────────────────

func handleModeratorStaffList(w http.ResponseWriter, r *http.Request) {
	user := getSessionUser(r)
	if user == nil || user.Role != "moderator" { jsonErr(w, "Unauthorized"); return }

	rows, err := DB.Query(`SELECT id,first_name,last_name,email,role,is_active FROM staffs WHERE role='staff' ORDER BY first_name,last_name`)
	if err != nil { log.Printf("mod staff list error: %v", err); jsonErr(w, "Database error"); return }
	defer rows.Close()

	type StaffItem struct {
		ID        int    `json:"id"`
		FirstName string `json:"first_name"`
		LastName  string `json:"last_name"`
		Email     string `json:"email"`
		Role      string `json:"role"`
		IsActive  bool   `json:"is_active"`
	}

	var staff []StaffItem
	for rows.Next() {
		var s StaffItem
		if rows.Scan(&s.ID, &s.FirstName, &s.LastName, &s.Email, &s.Role, &s.IsActive) == nil {
			staff = append(staff, s)
		}
	}
	if staff == nil { staff = []StaffItem{} }

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]any{"ok": true, "staff": staff})
}

func handleModeratorStaffLogs(w http.ResponseWriter, r *http.Request) {
	user := getSessionUser(r)
	if user == nil || user.Role != "moderator" { jsonErr(w, "Unauthorized"); return }

	var staffID int
	fmt.Sscanf(r.URL.Query().Get("staff_id"), "%d", &staffID)
	if staffID == 0 { jsonErr(w, "Invalid staff_id"); return }

	var firstName, lastName string
	if err := DB.QueryRow(`SELECT first_name,last_name FROM staffs WHERE id=? AND role='staff'`, staffID).
		Scan(&firstName, &lastName); err != nil {
		jsonErr(w, "Staff not found"); return
	}
	fullName := firstName + " " + lastName

	rows, err := DB.Query(`
		SELECT action_type, COALESCE(description,''), created_at
		FROM audit_logs
		WHERE performed_by = ? AND actor_role IN ('staff','moderator')
		ORDER BY created_at DESC
		LIMIT 200`, fullName)
	if err != nil { log.Printf("mod staff logs error: %v", err); jsonErr(w, "Database error"); return }
	defer rows.Close()

	type LogItem struct {
		ActionType  string    `json:"action_type"`
		Description string    `json:"description"`
		CreatedAt   time.Time `json:"created_at"`
	}

	var logs []LogItem
	for rows.Next() {
		var l LogItem
		if rows.Scan(&l.ActionType, &l.Description, &l.CreatedAt) == nil {
			logs = append(logs, l)
		}
	}
	if logs == nil { logs = []LogItem{} }

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]any{"ok": true, "logs": logs})
}

func handleModeratorElectionLive(w http.ResponseWriter, r *http.Request) {
	user := getSessionUser(r)
	if user == nil || user.Role != "moderator" { jsonErr(w, "Unauthorized"); return }

	type CandidateLive struct {
		FullName  string  `json:"full_name"`
		VoteCount int     `json:"vote_count"`
		Percent   float64 `json:"percent"`
	}
	type PositionLive struct {
		Position   string          `json:"position"`
		Candidates []CandidateLive `json:"candidates"`
	}
	type ElectionLive struct {
		ID         int    `json:"id"`
		Title      string `json:"title"`
		EndAt      string `json:"end_at"`
		TotalVotes int    `json:"total_votes"`
	}

	var elec ElectionLive
	if err := DB.QueryRow(`SELECT id,title,end_at,(SELECT COUNT(*) FROM votes WHERE election_id=elections.id) FROM elections WHERE is_active=1 AND end_at>NOW() ORDER BY created_at DESC LIMIT 1`).
		Scan(&elec.ID, &elec.Title, &elec.EndAt, &elec.TotalVotes); err != nil {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]any{"active": false})
		return
	}

	rows, err := DB.Query(`
		SELECT c.position, c.full_name, COUNT(v.id)
		FROM candidates c
		LEFT JOIN votes v ON v.candidate_id=c.id AND v.election_id=?
		WHERE c.election_id=?
		GROUP BY c.id, c.position, c.full_name
		ORDER BY c.position, COUNT(v.id) DESC`, elec.ID, elec.ID)
	if err != nil { log.Printf("mod election live error: %v", err); jsonErr(w, "Database error"); return }
	defer rows.Close()

	posMap := map[string]*PositionLive{}
	var posOrder []string
	for rows.Next() {
		var pos, name string; var votes int
		if rows.Scan(&pos, &name, &votes) == nil {
			if _, ok := posMap[pos]; !ok {
				posMap[pos] = &PositionLive{Position: pos}
				posOrder = append(posOrder, pos)
			}
			pct := 0.0
			if elec.TotalVotes > 0 { pct = float64(votes) / float64(elec.TotalVotes) * 100 }
			posMap[pos].Candidates = append(posMap[pos].Candidates, CandidateLive{FullName: name, VoteCount: votes, Percent: pct})
		}
	}

	var positions []PositionLive
	for _, p := range posOrder { positions = append(positions, *posMap[p]) }
	if positions == nil { positions = []PositionLive{} }

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]any{
		"active":    true,
		"election":  elec,
		"positions": positions,
	})
}

func handlePublicPastResults(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	type CandidateOut struct {
		FullName  string  `json:"full_name"`
		VoteCount int     `json:"vote_count"`
		Percent   float64 `json:"percent"`
	}
	type PositionOut struct {
		Position   string         `json:"position"`
		Candidates []CandidateOut `json:"candidates"`
	}
	type ElectionOut struct {
		ID         int           `json:"id"`
		Title      string        `json:"title"`
		EndAt      string        `json:"end_at"`
		TotalVotes int           `json:"total_votes"`
		Positions  []PositionOut `json:"positions"`
	}

	rows, err := DB.Query(`
		SELECT id, title, DATE_FORMAT(end_at, '%Y-%m-%dT%H:%i:%sZ'),
		       (SELECT COUNT(*) FROM votes WHERE election_id = elections.id)
		FROM elections
		WHERE is_active = 0 AND end_at <= NOW()
		ORDER BY end_at DESC`)
	if err != nil {
		log.Printf("past-results elections error: %v", err)
		json.NewEncoder(w).Encode(map[string]any{"ok": true, "elections": []any{}})
		return
	}
	defer rows.Close()

	var elections []ElectionOut
	for rows.Next() {
		var e ElectionOut
		if err := rows.Scan(&e.ID, &e.Title, &e.EndAt, &e.TotalVotes); err != nil {
			continue
		}

		cRows, err := DB.Query(`
			SELECT c.position, c.full_name, COUNT(v.id)
			FROM candidates c
			LEFT JOIN votes v ON v.candidate_id = c.id AND v.election_id = ?
			WHERE c.election_id = ?
			GROUP BY c.id, c.position, c.full_name
			ORDER BY c.position, COUNT(v.id) DESC`, e.ID, e.ID)
		if err != nil {
			e.Positions = []PositionOut{}
			elections = append(elections, e)
			continue
		}

		posMap := map[string]*PositionOut{}
		var posOrder []string
		for cRows.Next() {
			var pos, name string
			var votes int
			if cRows.Scan(&pos, &name, &votes) == nil {
				if _, ok := posMap[pos]; !ok {
					posMap[pos] = &PositionOut{Position: pos}
					posOrder = append(posOrder, pos)
				}
				pct := 0.0
				if e.TotalVotes > 0 {
					pct = float64(votes) / float64(e.TotalVotes) * 100
				}
				posMap[pos].Candidates = append(posMap[pos].Candidates, CandidateOut{
					FullName: name, VoteCount: votes, Percent: pct,
				})
			}
		}
		cRows.Close()

		for _, p := range posOrder {
			e.Positions = append(e.Positions, *posMap[p])
		}
		if e.Positions == nil {
			e.Positions = []PositionOut{}
		}
		elections = append(elections, e)
	}

	if elections == nil {
		elections = []ElectionOut{}
	}

	json.NewEncoder(w).Encode(map[string]any{"ok": true, "elections": elections})
}

func handleDashboardLive(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	res := getSessionResident(r)
	if res == nil {
		json.NewEncoder(w).Encode(map[string]any{"ok": false, "redirect": "/login"}); return
	}

	type CandidateLive struct {
		ID        int     `json:"id"`
		FullName  string  `json:"full_name"`
		VoteCount int     `json:"vote_count"`
		Percent   float64 `json:"percent"`
	}
	type PositionLive struct {
		Position   string          `json:"position"`
		Voted      bool            `json:"voted"`
		Candidates []CandidateLive `json:"candidates"`
	}
	type ElectionLive struct {
		ID          int    `json:"id"`
		Title       string `json:"title"`
		Description string `json:"description"`
		EndAt       string `json:"end_at"`
		TotalVotes  int    `json:"total_votes"`
	}

	var elec ElectionLive
	if err := DB.QueryRow(`
		SELECT id, title, COALESCE(description,''),
		       DATE_FORMAT(end_at,'%Y-%m-%dT%H:%i:%sZ'),
		       (SELECT COUNT(*) FROM votes WHERE election_id=elections.id)
		FROM elections
		WHERE is_active=1 AND end_at>NOW()
		ORDER BY created_at DESC LIMIT 1`).
		Scan(&elec.ID, &elec.Title, &elec.Description, &elec.EndAt, &elec.TotalVotes); err != nil {
		json.NewEncoder(w).Encode(map[string]any{"ok": true, "active": false}); return
	}

	votedPos := map[string]bool{}
	if vRows, err := DB.Query(`
		SELECT COALESCE(c.position,'')
		FROM votes v JOIN candidates c ON c.id=v.candidate_id
		WHERE v.election_id=? AND v.resident_id=?`, elec.ID, res.ID); err == nil {
		for vRows.Next() {
			var p string; if vRows.Scan(&p) == nil { votedPos[p] = true }
		}
		vRows.Close()
	}

	rows, err := DB.Query(`
		SELECT c.id, c.position, c.full_name, COUNT(v.id)
		FROM candidates c
		LEFT JOIN votes v ON v.candidate_id=c.id AND v.election_id=?
		WHERE c.election_id=?
		  AND (LOWER(c.position) NOT LIKE '%councilor%'
		       OR COALESCE(c.district,'') = ''
		       OR COALESCE(c.district,'') = ?)
		GROUP BY c.id, c.position, c.full_name
		ORDER BY
		  CASE LOWER(c.position) WHEN 'mayor' THEN 1 WHEN 'vice mayor' THEN 2 ELSE 3 END,
		  COUNT(v.id) DESC`, elec.ID, elec.ID, res.District)
	if err != nil {
		log.Printf("dashboard-live query error: %v", err)
		json.NewEncoder(w).Encode(map[string]any{"ok": false, "error": "db error"}); return
	}
	defer rows.Close()

	posMap := map[string]*PositionLive{}
	var posOrder []string
	for rows.Next() {
		var cid int; var pos, name string; var votes int
		if rows.Scan(&cid, &pos, &name, &votes) == nil {
			if _, ok := posMap[pos]; !ok {
				posMap[pos] = &PositionLive{Position: pos, Voted: votedPos[pos]}
				posOrder = append(posOrder, pos)
			}
			pct := 0.0
			if elec.TotalVotes > 0 { pct = float64(votes) / float64(elec.TotalVotes) * 100 }
			posMap[pos].Candidates = append(posMap[pos].Candidates, CandidateLive{
				ID: cid, FullName: name, VoteCount: votes, Percent: pct,
			})
		}
	}

	var positions []PositionLive
	for _, p := range posOrder { positions = append(positions, *posMap[p]) }
	if positions == nil { positions = []PositionLive{} }

	json.NewEncoder(w).Encode(map[string]any{
		"ok":        true,
		"active":    true,
		"election":  elec,
		"positions": positions,
	})
}

// ─── Admin Live Election API ───────────────────────────────────

func handleAdminElectionLive(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	// Auth: admin only
	role, id := parseSessionCookie(r)
	if role != "admin" || id == 0 {
		w.WriteHeader(http.StatusUnauthorized)
		json.NewEncoder(w).Encode(map[string]any{"ok": false, "error": "unauthorized"})
		return
	}

	// DB connectivity check
	if err := DB.Ping(); err != nil {
		w.WriteHeader(http.StatusServiceUnavailable)
		json.NewEncoder(w).Encode(map[string]any{"ok": false, "db_error": true, "error": "database connection incomplete"})
		return
	}

	type CandidateLive struct {
		ID        int     `json:"id"`
		FullName  string  `json:"full_name"`
		VoteCount int     `json:"vote_count"`
		Percent   float64 `json:"percent"`
	}
	type PositionLive struct {
		Position   string          `json:"position"`
		Candidates []CandidateLive `json:"candidates"`
	}
	type ElectionLive struct {
		ID          int    `json:"id"`
		Title       string `json:"title"`
		Description string `json:"description"`
		EndAt       string `json:"end_at"`
		TotalVotes  int    `json:"total_votes"`
	}

	var elec ElectionLive
	err := DB.QueryRow(`
		SELECT id, title, COALESCE(description,''),
		       DATE_FORMAT(end_at,'%Y-%m-%dT%H:%i:%sZ'),
		       (SELECT COUNT(*) FROM votes WHERE election_id=elections.id)
		FROM elections
		WHERE is_active=1 AND end_at>NOW()
		ORDER BY created_at DESC LIMIT 1`).
		Scan(&elec.ID, &elec.Title, &elec.Description, &elec.EndAt, &elec.TotalVotes)
	if err != nil {
		json.NewEncoder(w).Encode(map[string]any{"ok": true, "active": false})
		return
	}

	rows, err := DB.Query(`
		SELECT c.id, c.position, c.full_name, COUNT(v.id)
		FROM candidates c
		LEFT JOIN votes v ON v.candidate_id=c.id AND v.election_id=?
		WHERE c.election_id=?
		GROUP BY c.id, c.position, c.full_name
		ORDER BY
		  CASE LOWER(c.position) WHEN 'mayor' THEN 1 WHEN 'vice mayor' THEN 2 ELSE 3 END,
		  COUNT(v.id) DESC`, elec.ID, elec.ID)
	if err != nil {
		log.Printf("admin-election-live query error: %v", err)
		json.NewEncoder(w).Encode(map[string]any{"ok": false, "db_error": true, "error": "db error"})
		return
	}
	defer rows.Close()

	posMap := map[string]*PositionLive{}
	var posOrder []string
	for rows.Next() {
		var cid int
		var pos, name string
		var votes int
		if rows.Scan(&cid, &pos, &name, &votes) == nil {
			if _, ok := posMap[pos]; !ok {
				posMap[pos] = &PositionLive{Position: pos}
				posOrder = append(posOrder, pos)
			}
			pct := 0.0
			if elec.TotalVotes > 0 {
				pct = float64(votes) / float64(elec.TotalVotes) * 100
			}
			posMap[pos].Candidates = append(posMap[pos].Candidates, CandidateLive{
				ID: cid, FullName: name, VoteCount: votes, Percent: pct,
			})
		}
	}

	var positions []PositionLive
	for _, p := range posOrder {
		positions = append(positions, *posMap[p])
	}
	if positions == nil {
		positions = []PositionLive{}
	}

	json.NewEncoder(w).Encode(map[string]any{
		"ok":        true,
		"active":    true,
		"election":  elec,
		"positions": positions,
	})
}

// ─── Candidate Registration ───────────────────────────────────

const cocUploadDir = "./uploads/coc"

func ensureCocUploadDir() {
	if err := os.MkdirAll(cocUploadDir, 0750); err != nil {
		log.Fatalf("could not create COC upload dir: %v", err)
	}
}

func handleCandidateRegisterPage(w http.ResponseWriter, r *http.Request) {
	renderTemplate(w, "candidate-register.html", nil)
}

func handleCandidateRegisterSubmit(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	// 10 MB COC + form fields
	r.Body = http.MaxBytesReader(w, r.Body, 11<<20)
	if err := r.ParseMultipartForm(10 << 20); err != nil {
		json.NewEncoder(w).Encode(map[string]any{"ok": false, "error": "Request too large."})
		return
	}

	firstName    := strings.TrimSpace(r.FormValue("first_name"))
	middleName   := strings.TrimSpace(r.FormValue("middle_name"))
	lastName     := strings.TrimSpace(r.FormValue("last_name"))
	email        := strings.TrimSpace(r.FormValue("email"))
	password     := r.FormValue("password")
	ballotNumber := strings.TrimSpace(r.FormValue("ballot_number"))
	position     := strings.TrimSpace(r.FormValue("position"))
	district     := strings.TrimSpace(r.FormValue("district"))
	motto        := strings.TrimSpace(r.FormValue("motto"))

	// Validate required fields
	if firstName == "" || lastName == "" || email == "" || password == "" || position == "" || motto == "" {
		json.NewEncoder(w).Encode(map[string]any{"ok": false, "error": "All required fields must be filled."})
		return
	}
	if len(password) < 8 {
		json.NewEncoder(w).Encode(map[string]any{"ok": false, "error": "Password must be at least 8 characters."})
		return
	}
	validPositions := map[string]bool{"Mayor": true, "Vice Mayor": true, "Councilor": true}
	if !validPositions[position] {
		json.NewEncoder(w).Encode(map[string]any{"ok": false, "error": "Invalid position selected."})
		return
	}
	if position != "Councilor" {
		district = ""
	} else if district == "" {
		json.NewEncoder(w).Encode(map[string]any{"ok": false, "error": "District is required for Councilor."})
		return
	}
	if len(motto) > 300 {
		json.NewEncoder(w).Encode(map[string]any{"ok": false, "error": "Description must be 300 characters or less."})
		return
	}

	// Check DB connectivity
	if err := DB.Ping(); err != nil {
		json.NewEncoder(w).Encode(map[string]any{"ok": false, "error": "Database connection is unavailable. Please try again later."})
		return
	}

	// Check for duplicate email in candidate_applications
	var existingCount int
	DB.QueryRow("SELECT COUNT(*) FROM candidate_applications WHERE email=?", email).Scan(&existingCount)
	if existingCount > 0 {
		json.NewEncoder(w).Encode(map[string]any{"ok": false, "error": "An application with this email already exists."})
		return
	}

	// Ensure ballot number is unique; generate server-side if missing or taken
	if ballotNumber == "" {
		ballotNumber = generateUniqueBallotNumber()
	} else {
		var taken int
		DB.QueryRow("SELECT COUNT(*) FROM candidate_applications WHERE ballot_number=?", ballotNumber).Scan(&taken)
		if taken > 0 {
			ballotNumber = generateUniqueBallotNumber()
		}
	}

	// Save COC file
	file, header, err := r.FormFile("coc_file")
	if err != nil {
		json.NewEncoder(w).Encode(map[string]any{"ok": false, "error": "COC file is required."})
		return
	}
	defer file.Close()

	allowedCOC := map[string]string{
		"application/pdf": ".pdf",
		"image/jpeg":      ".jpg",
		"image/png":       ".png",
	}
	cocExt, ok := allowedCOC[header.Header.Get("Content-Type")]
	if !ok {
		// Fallback: sniff by filename extension
		switch strings.ToLower(filepath.Ext(header.Filename)) {
		case ".pdf":  cocExt = ".pdf"; ok = true
		case ".jpg", ".jpeg": cocExt = ".jpg"; ok = true
		case ".png":  cocExt = ".png"; ok = true
		}
	}
	if !ok {
		json.NewEncoder(w).Encode(map[string]any{"ok": false, "error": "Only PDF, JPG, or PNG files are accepted for the COC."})
		return
	}
	if header.Size > 10<<20 {
		json.NewEncoder(w).Encode(map[string]any{"ok": false, "error": "COC file must be under 10 MB."})
		return
	}

	ensureCocUploadDir()
	cocFilename := fmt.Sprintf("%d_coc_%s%s",
		time.Now().UnixNano(),
		sanitizeFilename(strings.TrimSuffix(header.Filename, filepath.Ext(header.Filename))),
		cocExt)
	dest, err := os.Create(filepath.Join(cocUploadDir, cocFilename))
	if err != nil {
		log.Printf("COC file create error: %v", err)
		json.NewEncoder(w).Encode(map[string]any{"ok": false, "error": "Could not save COC file."})
		return
	}
	defer dest.Close()
	io.Copy(dest, file)

	fullName := firstName
	if middleName != "" { fullName += " " + middleName }
	fullName += " " + lastName

	// Generate reference number
	refNum := fmt.Sprintf("CAND-%d", time.Now().UnixNano()%1_000_000)

	// Insert into candidate_applications table (pending admin approval)
	// NOTE: your migration must add columns: password VARCHAR(255), ballot_number VARCHAR(20)
	_, err = DB.Exec(`
		INSERT INTO candidate_applications
			(full_name, first_name, middle_name, last_name, email,
			 password, ballot_number,
			 position, district, motto, coc_file_path, ref_number, status, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, 'pending', NOW())`,
		fullName, firstName, middleName, lastName, email,
		password, ballotNumber,
		position, district, motto, cocFilename, refNum)
	if err != nil {
		os.Remove(filepath.Join(cocUploadDir, cocFilename))
		log.Printf("candidate_applications insert error: %v", err)
		json.NewEncoder(w).Encode(map[string]any{"ok": false, "error": "Could not save your application. Please try again."})
		return
	}

	log.Printf("✅  Candidate application: %s (%s) ballot:%s ref:%s", fullName, position, ballotNumber, refNum)
	json.NewEncoder(w).Encode(map[string]any{"ok": true, "ref": refNum, "ballot_number": ballotNumber})
}

// ─── Moderator: Candidate Verification ───────────────────────

// CandidateApp is the JSON shape sent to the moderator frontend
type CandidateApp struct {
	ID           int    `json:"id"`
	FullName     string `json:"full_name"`
	FirstName    string `json:"first_name"`
	MiddleName   string `json:"middle_name"`
	LastName     string `json:"last_name"`
	Email        string `json:"email"`
	Position     string `json:"position"`
	District     string `json:"district"`
	Motto        string `json:"motto"`
	BallotNumber string `json:"ballot_number"`
	RefNumber    string `json:"ref_number"`
	CocFilePath  string `json:"coc_file_path"`
	Status       string `json:"status"`
	IsVerified   bool   `json:"is_verified"`
	CreatedAt    string `json:"created_at"`
}

func handleModeratorCandidates(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	user := getSessionUser(r)
	if user == nil || user.Role != "moderator" {
		json.NewEncoder(w).Encode(map[string]any{"ok": false, "error": "unauthorized"}); return
	}
	rows, err := DB.Query(`
		SELECT id, full_name, COALESCE(first_name,''), COALESCE(middle_name,''), COALESCE(last_name,''),
		       email, position, COALESCE(district,''), COALESCE(motto,''),
		       COALESCE(ballot_number,''), COALESCE(ref_number,''),
		       COALESCE(coc_file_path,''), status, is_verified,
		       DATE_FORMAT(created_at,'%Y-%m-%dT%H:%i:%sZ')
		FROM candidate_applications
		ORDER BY is_verified ASC, created_at DESC`)
	if err != nil {
		log.Printf("moderator candidates query error: %v", err)
		json.NewEncoder(w).Encode(map[string]any{"ok": false, "error": "database error"}); return
	}
	defer rows.Close()
	var candidates []CandidateApp
	for rows.Next() {
		var ca CandidateApp
		if err := rows.Scan(&ca.ID, &ca.FullName, &ca.FirstName, &ca.MiddleName, &ca.LastName,
			&ca.Email, &ca.Position, &ca.District, &ca.Motto,
			&ca.BallotNumber, &ca.RefNumber, &ca.CocFilePath,
			&ca.Status, &ca.IsVerified, &ca.CreatedAt); err == nil {
			candidates = append(candidates, ca)
		}
	}
	if candidates == nil { candidates = []CandidateApp{} }
	json.NewEncoder(w).Encode(map[string]any{"ok": true, "candidates": candidates})
}

func handleModeratorCandidateVerify(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	if r.Method != http.MethodPost { jsonErr(w, "Method not allowed"); return }
	user := getSessionUser(r)
	if user == nil || user.Role != "moderator" {
		jsonErr(w, "unauthorized"); return
	}
	r.ParseForm()
	var candID int
	fmt.Sscanf(r.FormValue("candidate_id"), "%d", &candID)
	action := r.FormValue("action")
	note   := strings.TrimSpace(r.FormValue("note"))
	if candID <= 0 || (action != "approve" && action != "reject") {
		jsonErr(w, "Invalid request."); return
	}

	// Fetch candidate name for audit log
	var fullName string
	if err := DB.QueryRow(`SELECT full_name FROM candidate_applications WHERE id=?`, candID).Scan(&fullName); err != nil {
		jsonErr(w, "Candidate not found."); return
	}

	var isVerified int
	var status string
	if action == "approve" {
		isVerified, status = 1, "approved"
	} else {
		isVerified, status = 0, "rejected"
	}

	if _, err := DB.Exec(
		`UPDATE candidate_applications SET is_verified=?, status=?, updated_at=NOW() WHERE id=?`,
		isVerified, status, candID,
	); err != nil {
		log.Printf("candidate verify update error: %v", err)
		jsonErr(w, "Database error. Please try again."); return
	}

	// Audit log
	desc := fmt.Sprintf("%s candidate application: %s (ID %d)", action, fullName, candID)
	if note != "" { desc += " — Note: " + note }
	DB.Exec(`INSERT INTO audit_logs (action_type, description, performed_by, created_at) VALUES (?,?,?,NOW())`,
		action, desc, user.FullName)

	log.Printf("✅  Moderator %s %s candidate ID:%d", user.FullName, action, candID)
	json.NewEncoder(w).Encode(map[string]any{"ok": true})
}

// generateUniqueBallotNumber generates a server-side unique ballot number
// by picking a random value and verifying it is not already in the DB.
func generateUniqueBallotNumber() string {
	for attempts := 0; attempts < 50; attempts++ {
		a, _ := rand.Int(rand.Reader, big.NewInt(900))
		b, _ := rand.Int(rand.Reader, big.NewInt(900))
		bn := fmt.Sprintf("%d-%d", a.Int64()+100, b.Int64()+100)
		var count int
		DB.QueryRow("SELECT COUNT(*) FROM candidate_applications WHERE ballot_number=?", bn).Scan(&count)
		if count == 0 {
			return bn
		}
	}
	// Fallback: timestamp-based
	return fmt.Sprintf("%d", time.Now().UnixNano()%900000+100000)
}

// ─── Router ───────────────────────────────────────────────────

func setupRoutes() *http.ServeMux {
	mux := http.NewServeMux()
	mux.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir("./static"))))
	mux.Handle("/uploads/", http.StripPrefix("/uploads/", http.FileServer(http.Dir("./uploads"))))
	mux.HandleFunc("/", handleIndex)
	mux.HandleFunc("/api/election-live", handlePublicElectionLive)
	mux.HandleFunc("/api/past-results", handlePublicPastResults)
	for _, p := range []string{"/register", "/register.html"} {
		mux.HandleFunc(p, func(w http.ResponseWriter, r *http.Request) {
			if r.Method == http.MethodPost { handleRegisterSubmit(w, r) } else { handleRegisterPage(w, r) }
		})
	}
	for _, p := range []string{"/login", "/login.html"} {
		mux.HandleFunc(p, func(w http.ResponseWriter, r *http.Request) {
			if r.Method == http.MethodPost { handleLoginSubmit(w, r) } else { handleLoginPage(w, r) }
		})
	}
	mux.HandleFunc("/logout",                      handleLogout)
	mux.HandleFunc("/admin/logout",                handleLogout)
	mux.HandleFunc("/dashboard",                   handleDashboard)
	mux.HandleFunc("/api/dashboard-live",          handleDashboardLive)
	mux.HandleFunc("/vote",                        handleVote)
	mux.HandleFunc("/staff/dashboard",             handleStaffDashboard)
	mux.HandleFunc("/moderator/dashboard",         handleModeratorDashboard)
	mux.HandleFunc("/moderator/staff-list",        handleModeratorStaffList)
	mux.HandleFunc("/moderator/staff-logs",        handleModeratorStaffLogs)
	mux.HandleFunc("/moderator/election-live",     handleModeratorElectionLive)
	mux.HandleFunc("/moderator/candidates",           handleModeratorCandidates)
	mux.HandleFunc("/moderator/candidates/verify",    handleModeratorCandidateVerify)
	mux.HandleFunc("/staff/residents",             handleStaffResidents)
	mux.HandleFunc("/staff/verify",                handleStaffVerify)
	mux.HandleFunc("/admin/dashboard",             handleAdminDashboard)
	mux.HandleFunc("/admin/staff/create",          handleAdminStaffCreate)
	mux.HandleFunc("/admin/staff/update",          handleAdminStaffUpdate)
	mux.HandleFunc("/admin/staff/delete",          handleAdminStaffDelete)
	mux.HandleFunc("/admin/elections/create",      handleAdminElectionCreate)
	mux.HandleFunc("/admin/elections/launch",      handleAdminElectionLaunch)
	mux.HandleFunc("/admin/elections/cancel",      handleAdminElectionCancel)
	mux.HandleFunc("/admin/elections/end",         handleAdminElectionEnd)
	mux.HandleFunc("/admin/api/election-live",      handleAdminElectionLive)
	mux.HandleFunc("/admin/candidates/create",     handleAdminCandidateCreate)
	mux.HandleFunc("/admin/candidates/update",     handleAdminCandidateUpdate)
	mux.HandleFunc("/admin/candidates/delete",     handleAdminCandidateDelete)
	mux.HandleFunc("/forgot-password",             handleForgotPasswordPage)
	mux.HandleFunc("/forgot-password/send-otp",   handleSendOTP)
	mux.HandleFunc("/forgot-password/verify-otp", handleVerifyOTP)
	mux.HandleFunc("/forgot-password/reset",      handleResetPassword)
	for _, p := range []string{"/candidate/register", "/candidate-register"} {
		mux.HandleFunc(p, func(w http.ResponseWriter, r *http.Request) {
			if r.Method == http.MethodPost { handleCandidateRegisterSubmit(w, r) } else { handleCandidateRegisterPage(w, r) }
		})
	}
	mux.Handle("/uploads/coc/", http.StripPrefix("/uploads/coc/", http.FileServer(http.Dir(cocUploadDir))))
	return mux
}

// ─── Main ─────────────────────────────────────────────────────

func main() {
	ensureUploadDir(); initDB(); loadTemplates()
	port := getEnv("PORT", "8080")
	srv := &http.Server{
		Addr:         ":" + port,
		Handler:      setupRoutes(),
		ReadTimeout:  30 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}
	log.Printf("🚀  BotoHan running at http://localhost:%s", port)
	if err := srv.ListenAndServe(); err != nil { log.Fatalf("server error: %v", err) }
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" { return v }; return fallback
}