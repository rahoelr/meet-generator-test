package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	"golang.org/x/oauth2"
	"golang.org/x/oauth2/google"
	"google.golang.org/api/calendar/v3"
	"google.golang.org/api/option"
)

type BookingRequest struct {
	Ruangan      string   `json:"ruangan"`
	WaktuMulai   string   `json:"waktu_mulai"`
	WaktuSelesai string   `json:"waktu_selesai"`
	EmailPeserta []string `json:"email_peserta"`
}

var calendarSrv *calendar.Service

func initGoogleCalendar() {
	ctx := context.Background()

	b, err := os.ReadFile("credentials.json")
	if err != nil {
		log.Fatalf("Gagal membaca credentials.json: %v", err)
	}

	config, err := google.ConfigFromJSON(b, calendar.CalendarEventsScope)
	if err != nil {
		log.Fatalf("Gagal memparsing kredensial: %v", err)
	}

	tok := &oauth2.Token{
		AccessToken:  "",
		RefreshToken: "",
		Expiry:       time.Now().Add(-1 * time.Hour), // Set kedaluwarsa agar otomatis refresh saat start
		TokenType:    "Bearer",
	}

	client := config.Client(ctx, tok)
	calendarSrv, err = calendar.NewService(ctx, option.WithHTTPClient(client))
	if err != nil {
		log.Fatalf("Gagal membuat layanan kalender: %v", err)
	}
	fmt.Println("Google Calendar API siap digunakan!")
}

func createBookingHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req BookingRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Format JSON tidak valid", http.StatusBadRequest)
		return
	}

	var attendees []*calendar.EventAttendee
	for _, email := range req.EmailPeserta {
		attendees = append(attendees, &calendar.EventAttendee{Email: email})
	}

	event := &calendar.Event{
		Summary:     fmt.Sprintf("Booking Ruangan: %s", req.Ruangan),
		Description: "Dibuat otomatis oleh sistem backend.",
		Start: &calendar.EventDateTime{
			DateTime: req.WaktuMulai,
			TimeZone: "Asia/Jakarta",
		},
		End: &calendar.EventDateTime{
			DateTime: req.WaktuSelesai,
			TimeZone: "Asia/Jakarta",
		},
		Attendees: attendees,
		ConferenceData: &calendar.ConferenceData{
			CreateRequest: &calendar.CreateConferenceRequest{
				RequestId: fmt.Sprintf("booking-%d", time.Now().UnixNano()),
				ConferenceSolutionKey: &calendar.ConferenceSolutionKey{
					Type: "hangoutsMeet",
				},
			},
		},
	}

	createdEvent, err := calendarSrv.Events.Insert("primary", event).
		ConferenceDataVersion(1).
		SendUpdates("all").
		Do()

	if err != nil {
		http.Error(w, fmt.Sprintf("Gagal membuat event: %v", err), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"status":   "success",
		"meet_url": createdEvent.HangoutLink,
		"peserta":  len(req.EmailPeserta),
	})
}

func main() {
	initGoogleCalendar()
	http.HandleFunc("/api/book-room", createBookingHandler)
	fmt.Printf("🚀 Server berjalan di http://localhost:8080\n")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
