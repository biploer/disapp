package handler

import (
	"burning-notes/internal/dto"
	"burning-notes/internal/usecase"
	"burning-notes/internal/view/layout"
	"burning-notes/internal/view/preshow"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/google/uuid"
)

type messageHandler struct {
	message usecase.Message
	scheme  string
	domain  string
}

func (m messageHandler) createMessage(w http.ResponseWriter, r *http.Request) error {
	msg := r.FormValue("msg")
	formDur := r.FormValue("duration")

	ms, err := strconv.Atoi(formDur)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Incorrect duration input")
		return fmt.Errorf("invalid value of duration while handle creating message: %v", err)
	}

	durStr := ""
	if ms > 0 {
		durStr = fmt.Sprintf("%vms", ms)
	}

	var dur time.Duration
	if durStr != "" {
		var err error
		if dur, err = time.ParseDuration(durStr); err != nil {
			respondWithError(w, http.StatusInternalServerError, "Internal Server Error")
			return fmt.Errorf("invalid value of duration while handle creating message: %v", err)
		}
	}

	input := dto.CreateMessageInput{
		Body:     msg,
		Duration: dur,
	}

	output, err := m.message.CreateMessage(&input)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Internal Server Error")
		return fmt.Errorf("handling create message: %v", err)
	}

	url := m.scheme + "://" + m.domain + "/m/" + output.ID
	return layout.MessageCard("Ссылка на записку", url).Render(r.Context(), w)
}

func (m messageHandler) showPreview(w http.ResponseWriter, r *http.Request) error {
	const INCORRECT_URL = "Sorry, but your URL is incorrect"

	id := r.PathValue("uuid")
	parsedId, err := uuid.Parse(id)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		w.Write([]byte(INCORRECT_URL))
		return fmt.Errorf("invalid value of id while handle showPreview: %v", err)
	}

	output, err := m.message.CheckMessage(&dto.CheckMessageInput{ID: parsedId})
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte("Error occured while finding your message"))
		return err
	} else if !output.IsExist {
		_, err = w.Write([]byte(INCORRECT_URL))
		return err
	}

	return preshow.Index(id).Render(r.Context(), w)
}

func (m messageHandler) showMessage(w http.ResponseWriter, r *http.Request) error {
	id := r.FormValue("uuid")
	parsedId, err := uuid.Parse(id)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		w.Write([]byte("Sorry, but your id is incorrect"))
		return fmt.Errorf("invalid value of id while handle showMessage: %v", err)
	}

	output, err := m.message.TakeMessage(&dto.TakeMessageInput{ID: parsedId})
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		return fmt.Errorf("Error occured while getting your message")
	}

	return layout.MessageCard("Записка", output.Body).Render(r.Context(), w)
}
