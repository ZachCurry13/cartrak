package server

import (
	"log"
	"net/http"
	"strconv"
	"strings"
	"sync"

	"github.com/ZachCurry13/cartrak/internal/store"
)

type creds struct {
	Name     string `json:"name"`
	Password string `json:"password"`
	Role     string `json:"role"`
	OwnCar   bool   `json:"ownCar"`
	SeeMain  *bool  `json:"seeMain"` // read access to the first car; on unless said otherwise
}

// setupState tells the UI whether first-run setup is still needed.
func (s *Server) setupState(w http.ResponseWriter, r *http.Request) {
	ok(w, map[string]bool{"needsSetup": s.core().CountUsers() == 0})
}

// setup creates the first admin. It only works while there are no users.
// setupMu keeps first-time setup to one at a time.
var setupMu sync.Mutex

// dummyHash is compared against when the name is unknown. It is the hash of a random password nobody knows.
var dummyHash, _ = hashPassword(randToken())

func (s *Server) setup(w http.ResponseWriter, r *http.Request) {
	setupMu.Lock() // two first-time setups at once must not both make an administrator
	defer setupMu.Unlock()
	if s.core().CountUsers() != 0 {
		fail(w, 403, "already set up")
		return
	}
	var c creds
	if decode(r, &c) != nil || !validCreds(c) {
		fail(w, 400, "choose a name and a password of 10 to 72 characters")
		return
	}
	c.Name = strings.TrimSpace(c.Name) // a phone's keyboard likes to add a space
	if err := s.makeUser(c.Name, c.Password, "admin"); err != nil {
		fail(w, 500, "could not create user")
		return
	}
	u, _ := s.core().UserByName(c.Name)
	if err := s.startSession(w, r, u); err != nil {
		fail(w, 500, "session error")
		return
	}
	ok(w, u)
}

// validCreds: the password hash (bcrypt) reads 72 bytes and refuses more.
func validCreds(c creds) bool {
	return strings.TrimSpace(c.Name) != "" && len(c.Password) >= 10 && len(c.Password) <= 72
}

func (s *Server) makeUser(name, pass, role string) error {
	h, err := hashPassword(pass)
	if err != nil {
		return err
	}
	if err := s.core().CreateUser(strings.TrimSpace(name), h, role); err != nil {
		return err
	}
	if role == "admin" { // the first person to sign up, or one made by the seed, manages the first car
		s.grantNewUser(name, role, true)
	}
	return nil
}

func (s *Server) login(w http.ResponseWriter, r *http.Request) {
	ip := s.clientIP(r)
	if s.lim.blocked(ip) {
		fail(w, 429, "too many attempts, wait a minute")
		return
	}
	var c creds
	if decode(r, &c) != nil {
		fail(w, 400, "bad request")
		return
	}
	u, err := s.core().UserByName(strings.TrimSpace(c.Name))
	if err != nil { // not a wrong password, and not a try that counts
		fail(w, 500, "db error")
		return
	}
	hash := dummyHash // an unknown name takes as long as a wrong password, so the answer does not say which names exist
	if u != nil {
		hash = u.Hash
	}
	if checkPassword(hash, c.Password) != nil || u == nil {
		s.lim.fail(ip)
		s.logSignin(r, strings.TrimSpace(c.Name), false)
		fail(w, 401, "wrong name or password")
		return
	}
	if err := s.startSession(w, r, u); err != nil {
		fail(w, 500, "session error")
		return
	}
	s.logSignin(r, u.Name, true)
	ok(w, u)
}

func (s *Server) logout(w http.ResponseWriter, r *http.Request) {
	if c, err := r.Cookie(cookieName); err == nil {
		s.core().DeleteSession(c.Value)
	}
	http.SetCookie(w, &http.Cookie{Name: cookieName, Path: "/", MaxAge: -1})
	ok(w, "bye")
}

func (s *Server) listUsers(w http.ResponseWriter, r *http.Request) {
	us, err := s.core().ListUsers()
	if err != nil {
		fail(w, 500, "db error")
		return
	}
	type row struct {
		store.User
		SeesFirst bool `json:"seesFirst"` // may open the first car
	}
	cars, _ := s.core().ListCars()
	out := make([]row, 0, len(us))
	for _, u := range us {
		x := row{User: u}
		if len(cars) > 0 {
			x.SeesFirst = s.core().Access(u.ID, cars[0].ID) != ""
		}
		out = append(out, x)
	}
	ok(w, out)
}

func (s *Server) addUser(w http.ResponseWriter, r *http.Request) {
	var c creds
	if decode(r, &c) != nil || !validCreds(c) || (c.Role != "admin" && c.Role != "viewer") {
		fail(w, 400, "choose a name, a password of 10 to 72 characters and what the person may do")
		return
	}
	c.Name = strings.TrimSpace(c.Name)
	if u, err := s.core().UserByName(c.Name); err == nil && u != nil {
		fail(w, 409, "that name is taken")
		return
	}
	if !saved(w, s.makeUser(c.Name, c.Password, c.Role)) {
		return
	}
	if u, _ := s.core().UserByName(c.Name); u != nil && c.OwnCar {
		_ = s.core().SetOwnCar(u.ID, true)
	}
	s.grantNewUser(c.Name, c.Role, c.SeeMain == nil || *c.SeeMain)
	ok(w, "created")
}

func (s *Server) deleteUser(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if id == userFrom(r).ID {
		fail(w, 400, "you cannot delete yourself")
		return
	}
	if err := s.core().DeleteUser(id); err != nil {
		fail(w, 500, "db error")
		return
	}
	ok(w, "deleted")
}

var _ = store.User{}

// SeedAdmin creates the first admin from settings if there are no users. With
// reset set, it instead changes that user's password (account recovery).
func (s *Server) SeedAdmin(name, pass string, reset bool) {
	if pass == "" {
		return
	}
	var err error
	done := false
	if reset {
		var h string
		if h, err = hashPassword(pass); err == nil {
			done, err = s.core().SetPassword(name, h)
		}
	}
	if err == nil && !done && s.core().CountUsers() == 0 {
		done, err = true, s.makeUser(name, pass, "admin")
	}
	if reset && !done && err == nil {
		log.Printf("CARTRAK_RESET_ADMIN: nobody has the name in CARTRAK_ADMIN_USER, so no password was changed")
	}
	if err != nil { // too long, most likely: without an account, the first visitor could make one
		log.Printf("CARTRAK_ADMIN_PASS was not used, it must be 72 characters or shorter: %v", err)
	}
}

// me is who is signed in, with the reserve of the car on screen, which Home, Live and the planners on the phone use.
func (s *Server) me(w http.ResponseWriter, r *http.Request) {
	reserve := 20.0
	if s.Cfg != nil {
		reserve = s.Cfg.LowBatteryLevel()
	}
	u := userFrom(r)
	ok(w, struct {
		*store.User
		ReservePct float64 `json:"reservePct"`
		Birthday   string  `json:"birthday"` // the person's own, for the birthday theme
	}{u, reserve, s.core().Prefs(u.ID).Birthday})
}
