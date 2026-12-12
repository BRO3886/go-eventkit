package calendar

import (
	"encoding/json"
	"fmt"
	"time"

	"github.com/BRO3886/go-eventkit"
)

// rawEvent is the intermediate JSON representation from the ObjC bridge.
type rawEvent struct {
	ID                 string                 `json:"id"`
	Title              string                 `json:"title"`
	StartDate          *string                `json:"startDate"`
	EndDate            *string                `json:"endDate"`
	AllDay             bool                   `json:"allDay"`
	Location           *string                `json:"location"`
	Notes              *string                `json:"notes"`
	URL                *string                `json:"url"`
	ConferenceURL      *string                `json:"conferenceURL"`
	TravelTime         float64                `json:"travelTime"`
	SelfStatus         int                    `json:"selfStatus"`
	Calendar           string                 `json:"calendar"`
	CalendarID         string                 `json:"calendarID"`
	Status             int                    `json:"status"`
	Availability       int                    `json:"availability"`
	Organizer          *string                `json:"organizer"`
	Attendees          []rawAttendee          `json:"attendees"`
	Recurring          bool                   `json:"recurring"`
	RecurrenceRules    []rawRecurrenceRule    `json:"recurrenceRules"`
	IsDetached         bool                   `json:"isDetached"`
	OccurrenceDate     *string                `json:"occurrenceDate"`
	StructuredLocation *rawStructuredLocation `json:"structuredLocation"`
	Alerts             []rawAlert             `json:"alerts"`
	CreatedAt          *string                `json:"createdAt"`
	ModifiedAt         *string                `json:"modifiedAt"`
	TimeZone           *string                `json:"timeZone"`
}

type rawAttendee struct {
	Name   string `json:"name"`
	Email  string `json:"email"`
	Status int    `json:"status"`
}

type rawAlert struct {
	RelativeOffset float64 `json:"relativeOffset"`
}

type rawCalendar struct {
	ID       string `json:"id"`
	Title    string `json:"title"`
	Type     int    `json:"type"`
	Color    string `json:"color"`
	Source   string `json:"source"`
	ReadOnly bool   `json:"readOnly"`
}

type rawRecurrenceRule struct {
	Frequency       int                      `json:"frequency"`
	Interval        int                      `json:"interval"`
	DaysOfTheWeek   []rawRecurrenceDayOfWeek `json:"daysOfTheWeek,omitempty"`
	DaysOfTheMonth  []int                    `json:"daysOfTheMonth,omitempty"`
	MonthsOfTheYear []int                    `json:"monthsOfTheYear,omitempty"`
	WeeksOfTheYear  []int                    `json:"weeksOfTheYear,omitempty"`
	DaysOfTheYear   []int                    `json:"daysOfTheYear,omitempty"`
	SetPositions    []int                    `json:"setPositions,omitempty"`
	End             *rawRecurrenceEnd        `json:"end,omitempty"`
}

type rawRecurrenceDayOfWeek struct {
	DayOfTheWeek int `json:"dayOfTheWeek"`
	WeekNumber   int `json:"weekNumber"`
}

type rawRecurrenceEnd struct {
	EndDate         *string `json:"endDate,omitempty"`
	OccurrenceCount int     `json:"occurrenceCount,omitempty"`
}

type rawStructuredLocation struct {
	Title     string   `json:"title"`
	Latitude  *float64 `json:"latitude,omitempty"`
	Longitude *float64 `json:"longitude,omitempty"`
	Radius    *float64 `json:"radius,omitempty"`
}

// parseISO8601 parses an ISO 8601 date string from the bridge.
func parseISO8601(s string) time.Time {
	if s == "" {
		return time.Time{}
	}
	// Try with fractional seconds first.
	t, err := time.Parse("2006-01-02T15:04:05.000Z", s)
	if err == nil {
		return t
	}
	// Try without fractional seconds.
	t, err = time.Parse("2006-01-02T15:04:05Z", s)
	if err == nil {
		return t
	}
	// Try standard RFC3339.
	t, err = time.Parse(time.RFC3339, s)
	if err == nil {
		return t
	}
	return time.Time{}
}

func convertRawEvent(r rawEvent) Event {
	e := Event{
		ID:           r.ID,
		Title:        r.Title,
		AllDay:       r.AllDay,
		Calendar:     r.Calendar,
		CalendarID:   r.CalendarID,
		Status:       EventStatus(r.Status),
		Availability: Availability(r.Availability),
		Recurring:    r.Recurring,
		IsDetached:   r.IsDetached,
	}

	if r.StartDate != nil {
		e.StartDate = parseISO8601(*r.StartDate)
	}
	if r.EndDate != nil {
		e.EndDate = parseISO8601(*r.EndDate)
	}
	if r.Location != nil {
		e.Location = *r.Location
	}
	if r.Notes != nil {
		e.Notes = *r.Notes
	}
	if r.URL != nil {
		e.URL = *r.URL
	}
	if r.Organizer != nil {
		e.Organizer = *r.Organizer
	}
	if r.CreatedAt != nil {
		e.CreatedAt = parseISO8601(*r.CreatedAt)
	}
	if r.ModifiedAt != nil {
		e.ModifiedAt = parseISO8601(*r.ModifiedAt)
	}
	if r.TimeZone != nil {
		e.TimeZone = *r.TimeZone
	}
	if r.ConferenceURL != nil && *r.ConferenceURL != "" {
		e.ConferenceURL = *r.ConferenceURL
	} else {
		// Private accessor absent or empty — fall back to pure-Go detection.
		e.ConferenceURL = DetectConferenceURL(e.URL, e.Location, e.Notes)
	}
	if r.TravelTime > 0 {
		e.TravelTime = time.Duration(r.TravelTime) * time.Second
	}
	e.SelfStatus = ParticipantStatus(r.SelfStatus)
	if r.OccurrenceDate != nil {
		t := parseISO8601(*r.OccurrenceDate)
		if !t.IsZero() {
			e.OccurrenceDate = &t
		}
	}

	// Convert attendees.
	e.Attendees = make([]Attendee, len(r.Attendees))
	for i, a := range r.Attendees {
		e.Attendees[i] = Attendee{
			Name:   a.Name,
			Email:  a.Email,
			Status: ParticipantStatus(a.Status),
		}
	}

	// Convert alerts.
	e.Alerts = make([]Alert, len(r.Alerts))
	for i, a := range r.Alerts {
		e.Alerts[i] = Alert{
			RelativeOffset: time.Duration(a.RelativeOffset) * time.Second,
		}
	}

	// Convert recurrence rules.
	e.RecurrenceRules = make([]eventkit.RecurrenceRule, len(r.RecurrenceRules))
	for i, rr := range r.RecurrenceRules {
		rule := eventkit.RecurrenceRule{
			Frequency:       eventkit.RecurrenceFrequency(rr.Frequency),
			Interval:        rr.Interval,
			DaysOfTheMonth:  rr.DaysOfTheMonth,
			MonthsOfTheYear: rr.MonthsOfTheYear,
			WeeksOfTheYear:  rr.WeeksOfTheYear,
			DaysOfTheYear:   rr.DaysOfTheYear,
			SetPositions:    rr.SetPositions,
		}
		for _, dow := range rr.DaysOfTheWeek {
			rule.DaysOfTheWeek = append(rule.DaysOfTheWeek, eventkit.RecurrenceDayOfWeek{
				DayOfTheWeek: eventkit.Weekday(dow.DayOfTheWeek),
				WeekNumber:   dow.WeekNumber,
			})
		}
		if rr.End != nil {
			end := &eventkit.RecurrenceEnd{
				OccurrenceCount: rr.End.OccurrenceCount,
			}
			if rr.End.EndDate != nil {
				t := parseISO8601(*rr.End.EndDate)
				if !t.IsZero() {
					end.EndDate = &t
				}
			}
			rule.End = end
		}
		e.RecurrenceRules[i] = rule
	}

	// Convert structured location.
	if r.StructuredLocation != nil {
		sl := &eventkit.StructuredLocation{
			Title: r.StructuredLocation.Title,
		}
		if r.StructuredLocation.Latitude != nil {
			sl.Latitude = *r.StructuredLocation.Latitude
		}
		if r.StructuredLocation.Longitude != nil {
			sl.Longitude = *r.StructuredLocation.Longitude
		}
		if r.StructuredLocation.Radius != nil {
			sl.Radius = *r.StructuredLocation.Radius
		}
		e.StructuredLocation = sl
	}

	return e
}

func parseEventsJSON(jsonStr string) ([]Event, error) {
	var raw []rawEvent
	if err := json.Unmarshal([]byte(jsonStr), &raw); err != nil {
		return nil, fmt.Errorf("calendar: failed to parse events JSON: %w", err)
	}

	events := make([]Event, len(raw))
	for i, r := range raw {
		events[i] = convertRawEvent(r)
	}
	return events, nil
}

func parseEventJSON(jsonStr string) (*Event, error) {
	var raw rawEvent
	if err := json.Unmarshal([]byte(jsonStr), &raw); err != nil {
		return nil, fmt.Errorf("calendar: failed to parse event JSON: %w", err)
	}

	e := convertRawEvent(raw)
	return &e, nil
}

type rawAvailabilitySpan struct {
	StartDate *string `json:"startDate"`
	EndDate   *string `json:"endDate"`
	Type      int     `json:"type"`
}

func parseAvailabilityJSON(jsonStr string) (map[string][]AvailabilitySpan, error) {
	var raw map[string][]rawAvailabilitySpan
	if err := json.Unmarshal([]byte(jsonStr), &raw); err != nil {
		return nil, fmt.Errorf("calendar: failed to parse availability JSON: %w", err)
	}
	out := make(map[string][]AvailabilitySpan, len(raw))
	for addr, spans := range raw {
		converted := make([]AvailabilitySpan, 0, len(spans))
		for _, s := range spans {
			span := AvailabilitySpan{Type: AvailabilityType(s.Type)}
			if s.StartDate != nil {
				span.Start = parseISO8601(*s.StartDate)
			}
			if s.EndDate != nil {
				span.End = parseISO8601(*s.EndDate)
			}
			converted = append(converted, span)
		}
		out[addr] = converted
	}
	return out, nil
}

type rawInvitation struct {
	Title     string  `json:"title"`
	StartDate *string `json:"startDate"`
	EndDate   *string `json:"endDate"`
	Location  *string `json:"location"`
	Organizer *string `json:"organizer"`
	Status    int     `json:"status"`
	AllDay    bool    `json:"allDay"`
}

func parseInvitationsJSON(jsonStr string) ([]Invitation, error) {
	var raw []rawInvitation
	if err := json.Unmarshal([]byte(jsonStr), &raw); err != nil {
		return nil, fmt.Errorf("calendar: failed to parse invitations JSON: %w", err)
	}
	out := make([]Invitation, len(raw))
	for i, r := range raw {
		inv := Invitation{
			Title:  r.Title,
			Status: ParticipantStatus(r.Status),
			AllDay: r.AllDay,
		}
		if r.StartDate != nil {
			inv.Start = parseISO8601(*r.StartDate)
		}
		if r.EndDate != nil {
			inv.End = parseISO8601(*r.EndDate)
		}
		if r.Location != nil {
			inv.Location = *r.Location
		}
		if r.Organizer != nil {
			inv.Organizer = *r.Organizer
		}
		out[i] = inv
	}
	return out, nil
}

func parseCalendarsJSON(jsonStr string) ([]Calendar, error) {
	var raw []rawCalendar
	if err := json.Unmarshal([]byte(jsonStr), &raw); err != nil {
		return nil, fmt.Errorf("calendar: failed to parse calendars JSON: %w", err)
	}

	calendars := make([]Calendar, len(raw))
	for i, r := range raw {
		calendars[i] = Calendar{
			ID:       r.ID,
			Title:    r.Title,
			Type:     CalendarType(r.Type),
			Color:    r.Color,
			Source:   r.Source,
			ReadOnly: r.ReadOnly,
		}
	}
	return calendars, nil
}

// --- JSON marshaling for writes ---

type createEventJSON struct {
	Title                 string                  `json:"title"`
	StartDate             string                  `json:"startDate"`
	EndDate               string                  `json:"endDate"`
	AllDay                bool                    `json:"allDay"`
	Location              string                  `json:"location,omitempty"`
	Notes                 string                  `json:"notes,omitempty"`
	URL                   string                  `json:"url,omitempty"`
	Calendar              string                  `json:"calendar,omitempty"`
	Alerts                []alertJSON             `json:"alerts,omitempty"`
	SuppressDefaultAlarms bool                    `json:"suppressDefaultAlarms,omitempty"`
	TimeZone              string                  `json:"timeZone,omitempty"`
	RecurrenceRules       []recurrenceRuleJSON    `json:"recurrenceRules,omitempty"`
	StructuredLocation    *structuredLocationJSON `json:"structuredLocation,omitempty"`
	Attendees             []attendeeInputJSON     `json:"attendees,omitempty"`
	TravelTime            float64                 `json:"travelTime,omitempty"`
	Availability          *int                    `json:"availability,omitempty"`
}

// marshalAvailability validates a writable availability value and returns it
// as the EKEventAvailability integer the bridge expects.
func marshalAvailability(a *Availability) (*int, error) {
	if a == nil {
		return nil, nil
	}
	switch *a {
	case AvailabilityBusy, AvailabilityFree, AvailabilityTentative, AvailabilityUnavailable:
		v := int(*a)
		return &v, nil
	default:
		return nil, fmt.Errorf("calendar: invalid availability %d (want busy, free, tentative or unavailable)", int(*a))
	}
}

type attendeeInputJSON struct {
	Email string `json:"email"`
	Name  string `json:"name,omitempty"`
}

func marshalAttendeeInputs(attendees []AttendeeInput) []attendeeInputJSON {
	if len(attendees) == 0 {
		return nil
	}
	out := make([]attendeeInputJSON, len(attendees))
	for i, a := range attendees {
		out[i] = attendeeInputJSON{Email: a.Email, Name: a.Name}
	}
	return out
}

type alertJSON struct {
	RelativeOffset float64 `json:"relativeOffset"`
}

type recurrenceRuleJSON struct {
	Frequency       int                       `json:"frequency"`
	Interval        int                       `json:"interval"`
	DaysOfTheWeek   []recurrenceDayOfWeekJSON `json:"daysOfTheWeek,omitempty"`
	DaysOfTheMonth  []int                     `json:"daysOfTheMonth,omitempty"`
	MonthsOfTheYear []int                     `json:"monthsOfTheYear,omitempty"`
	WeeksOfTheYear  []int                     `json:"weeksOfTheYear,omitempty"`
	DaysOfTheYear   []int                     `json:"daysOfTheYear,omitempty"`
	SetPositions    []int                     `json:"setPositions,omitempty"`
	End             *recurrenceEndJSON        `json:"end,omitempty"`
}

type recurrenceDayOfWeekJSON struct {
	DayOfTheWeek int `json:"dayOfTheWeek"`
	WeekNumber   int `json:"weekNumber"`
}

type recurrenceEndJSON struct {
	EndDate         string `json:"endDate,omitempty"`
	OccurrenceCount int    `json:"occurrenceCount,omitempty"`
}

type structuredLocationJSON struct {
	Title     string  `json:"title"`
	Latitude  float64 `json:"latitude,omitempty"`
	Longitude float64 `json:"longitude,omitempty"`
	Radius    float64 `json:"radius,omitempty"`
}

func marshalRecurrenceRules(rules []eventkit.RecurrenceRule) []recurrenceRuleJSON {
	result := make([]recurrenceRuleJSON, len(rules))
	for i, r := range rules {
		rj := recurrenceRuleJSON{
			Frequency:       int(r.Frequency),
			Interval:        r.Interval,
			DaysOfTheMonth:  r.DaysOfTheMonth,
			MonthsOfTheYear: r.MonthsOfTheYear,
			WeeksOfTheYear:  r.WeeksOfTheYear,
			DaysOfTheYear:   r.DaysOfTheYear,
			SetPositions:    r.SetPositions,
		}
		for _, dow := range r.DaysOfTheWeek {
			rj.DaysOfTheWeek = append(rj.DaysOfTheWeek, recurrenceDayOfWeekJSON{
				DayOfTheWeek: int(dow.DayOfTheWeek),
				WeekNumber:   dow.WeekNumber,
			})
		}
		if r.End != nil {
			ej := &recurrenceEndJSON{
				OccurrenceCount: r.End.OccurrenceCount,
			}
			if r.End.EndDate != nil {
				ej.EndDate = r.End.EndDate.UTC().Format("2006-01-02T15:04:05.000Z")
			}
			rj.End = ej
		}
		result[i] = rj
	}
	return result
}

func marshalStructuredLocation(sl *eventkit.StructuredLocation) *structuredLocationJSON {
	if sl == nil {
		return nil
	}
	return &structuredLocationJSON{
		Title:     sl.Title,
		Latitude:  sl.Latitude,
		Longitude: sl.Longitude,
		Radius:    sl.Radius,
	}
}

func marshalCreateInput(input CreateEventInput) ([]byte, error) {
	j := createEventJSON{
		Title:                 input.Title,
		StartDate:             input.StartDate.UTC().Format("2006-01-02T15:04:05.000Z"),
		EndDate:               input.EndDate.UTC().Format("2006-01-02T15:04:05.000Z"),
		AllDay:                input.AllDay,
		Location:              input.Location,
		Notes:                 input.Notes,
		URL:                   input.URL,
		Calendar:              input.Calendar,
		TimeZone:              input.TimeZone,
		SuppressDefaultAlarms: input.SuppressDefaultAlarms,
	}

	if len(input.Alerts) > 0 {
		j.Alerts = make([]alertJSON, len(input.Alerts))
		for i, a := range input.Alerts {
			j.Alerts[i] = alertJSON{RelativeOffset: a.RelativeOffset.Seconds()}
		}
	}

	if len(input.RecurrenceRules) > 0 {
		j.RecurrenceRules = marshalRecurrenceRules(input.RecurrenceRules)
	}

	j.StructuredLocation = marshalStructuredLocation(input.StructuredLocation)
	j.Attendees = marshalAttendeeInputs(input.Attendees)
	if input.TravelTime > 0 {
		j.TravelTime = input.TravelTime.Seconds()
	}
	availability, err := marshalAvailability(input.Availability)
	if err != nil {
		return nil, err
	}
	j.Availability = availability

	return json.Marshal(j)
}

// --- JSON marshaling for calendar writes ---

type createCalendarJSON struct {
	Title  string `json:"title"`
	Source string `json:"source,omitempty"`
	Color  string `json:"color,omitempty"`
}

func marshalCreateCalendarInput(input CreateCalendarInput) ([]byte, error) {
	j := createCalendarJSON{
		Title:  input.Title,
		Source: input.Source,
		Color:  input.Color,
	}
	return json.Marshal(j)
}

func marshalUpdateCalendarInput(input UpdateCalendarInput) ([]byte, error) {
	m := make(map[string]any)
	if input.Title != nil {
		m["title"] = *input.Title
	}
	if input.Color != nil {
		m["color"] = *input.Color
	}
	return json.Marshal(m)
}

func marshalUpdateInput(input UpdateEventInput) ([]byte, error) {
	m := make(map[string]any)

	if input.Title != nil {
		m["title"] = *input.Title
	}
	if input.StartDate != nil {
		m["startDate"] = input.StartDate.UTC().Format("2006-01-02T15:04:05.000Z")
	}
	if input.EndDate != nil {
		m["endDate"] = input.EndDate.UTC().Format("2006-01-02T15:04:05.000Z")
	}
	if input.AllDay != nil {
		m["allDay"] = *input.AllDay
	}
	if input.Location != nil {
		m["location"] = *input.Location
	}
	if input.Notes != nil {
		m["notes"] = *input.Notes
	}
	if input.URL != nil {
		m["url"] = *input.URL
	}
	if input.Calendar != nil {
		m["calendar"] = *input.Calendar
	}
	if input.TimeZone != nil {
		m["timeZone"] = *input.TimeZone
	}
	if input.Alerts != nil {
		alerts := make([]alertJSON, len(*input.Alerts))
		for i, a := range *input.Alerts {
			alerts[i] = alertJSON{RelativeOffset: a.RelativeOffset.Seconds()}
		}
		m["alerts"] = alerts
	}
	if input.RecurrenceRules != nil {
		m["recurrenceRules"] = marshalRecurrenceRules(*input.RecurrenceRules)
	}
	if input.StructuredLocation != nil {
		m["structuredLocation"] = marshalStructuredLocation(input.StructuredLocation)
	}
	if len(input.Attendees) > 0 {
		m["attendees"] = marshalAttendeeInputs(input.Attendees)
	}
	if input.TravelTime != nil {
		m["travelTime"] = input.TravelTime.Seconds()
	}
	availability, err := marshalAvailability(input.Availability)
	if err != nil {
		return nil, err
	}
	if availability != nil {
		m["availability"] = *availability
	}

	return json.Marshal(m)
}

// formatOccurrenceDate renders an occurrence date the way the bridge parses
// it: UTC with millisecond precision, matching the occurrenceDate it emits.
func formatOccurrenceDate(t time.Time) string {
	return t.UTC().Format("2006-01-02T15:04:05.000Z")
}
