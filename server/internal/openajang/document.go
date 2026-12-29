package openajang

import (
	"encoding/json"
	"strings"
	"time"
)

type address struct {
	Street   string `json:"street,omitempty"`
	Locality string `json:"locality,omitempty"`
	Region   string `json:"region,omitempty"`
	Country  string `json:"country,omitempty"`
}

type physicalLocation struct {
	Name         string   `json:"name,omitempty"`
	Address      *address `json:"address,omitempty"`
	URL          string   `json:"url,omitempty"`
	Status       string   `json:"status,omitempty"`
	Instructions string   `json:"instructions,omitempty"`
}

type virtualLocation struct {
	Status       string `json:"status,omitempty"`
	URL          string `json:"url,omitempty"`
	Platform     string `json:"platform,omitempty"`
	Instructions string `json:"instructions,omitempty"`
}

type location struct {
	Type     string            `json:"type"`
	Physical *physicalLocation `json:"physical,omitempty"`
	Virtual  *virtualLocation  `json:"virtual,omitempty"`
}

type organizer struct {
	Name string `json:"name"`
	URL  string `json:"url,omitempty"`
}

type registration struct {
	Required     bool   `json:"required"`
	Status       string `json:"status,omitempty"`
	URL          string `json:"url,omitempty"`
	Instructions string `json:"instructions,omitempty"`
}

type image struct {
	URL string `json:"url"`
}

type eventDocument struct {
	Schema           string        `json:"$schema"`
	OpenAjang        string        `json:"openajang"`
	Type             string        `json:"type"`
	ID               string        `json:"id"`
	URL              string        `json:"url"`
	Title            string        `json:"title"`
	Summary          string        `json:"summary,omitempty"`
	Description      string        `json:"description,omitempty"`
	Status           string        `json:"status"`
	StatusNote       string        `json:"status_note,omitempty"`
	StartsAt         string        `json:"starts_at"`
	EndsAt           string        `json:"ends_at,omitempty"`
	TimeZone         string        `json:"time_zone,omitempty"`
	PreviousStartsAt []string      `json:"previous_starts_at,omitempty"`
	Location         location      `json:"location"`
	Organizer        organizer     `json:"organizer"`
	Registration     *registration `json:"registration,omitempty"`
	Image            *image        `json:"image,omitempty"`
	Tags             []string      `json:"tags,omitempty"`
	UpdatedAt        string        `json:"updated_at"`
}

func buildEventDocument(ev Event) eventDocument {
	locType := strings.TrimSpace(ev.AttendanceMode)
	loc := location{
		Type: locType,
	}
	if locType == "physical" || locType == "hybrid" {
		venueName := strings.TrimSpace(ev.VenueName)
		venueStatus := normalizeVenueStatus(ev.VenueStatus)
		if venueName == "" && venueStatus != "to_be_announced" {
			venueStatus = "to_be_announced"
		}
		phys := &physicalLocation{
			Name:         venueName,
			URL:          strings.TrimSpace(ev.VenueURL),
			Status:       venueStatus,
			Instructions: strings.TrimSpace(ev.VenueInstructions),
		}
		street := strings.TrimSpace(ev.VenueAddress)
		locality := strings.TrimSpace(ev.VenueCity)
		region := strings.TrimSpace(ev.VenueRegion)
		country := normalizeISOCountry(ev.VenueCountry)
		if street != "" || locality != "" || region != "" || country != "" {
			phys.Address = &address{
				Street:   street,
				Locality: locality,
				Region:   region,
				Country:  country,
			}
		}
		loc.Physical = phys
	}
	if locType == "virtual" || locType == "hybrid" {
		onlineURL := strings.TrimSpace(ev.VirtualURL)
		onlinePlatform := strings.TrimSpace(ev.VirtualPlatform)
		onlineInstructions := strings.TrimSpace(ev.VirtualInstructions)
		virt := &virtualLocation{
			URL:          onlineURL,
			Platform:     onlinePlatform,
			Instructions: onlineInstructions,
		}
		if onlineURL == "" && onlineInstructions == "" {
			virt.Status = "to_be_announced"
		}
		loc.Virtual = virt
	}

	var reg *registration
	if regURL := strings.TrimSpace(ev.RegistrationURL); regURL != "" {
		regStatus := "open"
		status := strings.TrimSpace(ev.Status)
		if status == "cancelled" || status == "completed" {
			regStatus = "closed"
		}
		reg = &registration{
			Required:     true,
			Status:       regStatus,
			URL:          regURL,
			Instructions: strings.TrimSpace(ev.RegistrationInstructions),
		}
	}

	var img *image
	if coverURL := strings.TrimSpace(ev.CoverImageURL); coverURL != "" {
		img = &image{
			URL: coverURL,
		}
	}

	updatedAt := strings.TrimSpace(ev.UpdatedAt)
	if t, err := time.Parse(time.RFC3339, updatedAt); err == nil {
		updatedAt = t.UTC().Format(time.RFC3339)
	}

	return eventDocument{
		Schema:           SchemaURL,
		OpenAjang:        Version,
		Type:             "event",
		ID:               strings.TrimSpace(ev.ID),
		URL:              strings.TrimSpace(ev.PageURL),
		Title:            strings.TrimSpace(ev.Title),
		Summary:          strings.TrimSpace(ev.Summary),
		Description:      strings.TrimSpace(ev.Description),
		Status:           strings.TrimSpace(ev.Status),
		StatusNote:       strings.TrimSpace(ev.StatusNote),
		StartsAt:         strings.TrimSpace(ev.StartsAt),
		EndsAt:           strings.TrimSpace(ev.EndsAt),
		TimeZone:         strings.TrimSpace(ev.TimeZone),
		PreviousStartsAt: cleanPreviousStartsAt(ev.PreviousStartsAt),
		Location:         loc,
		Organizer: organizer{
			Name: strings.TrimSpace(ev.OrganizerName),
			URL:  strings.TrimSpace(ev.OrganizerURL),
		},
		Registration: reg,
		Image:        img,
		Tags:         dedupeTags(ev.Tags),
		UpdatedAt:    updatedAt,
	}
}

// RenderEventJSON renders an event as formatted OpenAjang 0.1 JSON.
func RenderEventJSON(ev Event) ([]byte, error) {
	doc := buildEventDocument(ev)
	payload, err := json.MarshalIndent(doc, "", "  ")
	if err != nil {
		return nil, err
	}
	return append(payload, '\n'), nil
}
