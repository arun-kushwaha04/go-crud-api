package student

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"reflect"
	"strconv"

	"github.com/arun-kushwaha04/crud-api/internal/storage"
	"github.com/arun-kushwaha04/crud-api/internal/types"
	"github.com/arun-kushwaha04/crud-api/internal/utils/response"
	"github.com/go-playground/validator/v10"
)

func New(storage storage.Storage) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		slog.Info("creating a student")

		var student types.Student

		err := json.NewDecoder(r.Body).Decode(&student)

		if errors.Is(err, io.EOF) {
			response.WriteJson(&w, http.StatusBadRequest, response.GeneralError(fmt.Errorf("empty body")))
			return
		}

		if err != nil {
			response.WriteJson(&w, http.StatusBadRequest, response.GeneralError(err))
			return
		}

		// request validation
		if err := validator.New().Struct(student); err != nil {
			validateErrs := err.(validator.ValidationErrors)
			response.WriteJson(&w, http.StatusBadRequest, response.ValidationError(validateErrs))
			return
		}

		newId, err := storage.CreateStudent(student.Name, student.Email, student.Age)

		if err != nil {
			response.WriteJson(&w, http.StatusInternalServerError, err)
			return
		}

		response.WriteJson(&w, http.StatusCreated, map[string]int64{"id": newId})
	}
}

func Get(storage storage.Storage) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("id")

		slog.Info("fetching student with id", slog.String("id", id))

		studentId, err := strconv.Atoi(id)
		if err != nil {
			response.WriteJson(&w, http.StatusBadRequest, response.GeneralError(err))
			return
		}

		student, err := storage.GetStudent(int64(studentId))

		if err != nil {
			if err == sql.ErrNoRows {
				response.WriteJson(&w, http.StatusNotFound, response.GeneralError((fmt.Errorf("no record with id %d", studentId))))
			} else {
				response.WriteJson(&w, http.StatusInternalServerError, response.GeneralError(err))
			}
			return
		}

		response.WriteJson(&w, http.StatusOK, student)
	}
}

func GetList(storage storage.Storage) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		slog.Info("fetching all students")

		students, err := storage.GetStudents()

		if err != nil {
			response.WriteJson(&w, http.StatusInternalServerError, err)
			return
		}

		response.WriteJson(&w, http.StatusOK, students)
	}
}

func Update(storage storage.Storage) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {

		var student types.Student

		err := json.NewDecoder(r.Body).Decode(&student)

		v := reflect.ValueOf(student)
		field := v.FieldByName("id")

		if field.IsValid() {
			response.WriteJson(&w, http.StatusBadRequest, response.GeneralError(fmt.Errorf("no id provided")))
			return
		}

		slog.Info("updating student", slog.Int64("id", student.Id))

		if err := validator.New().Struct(student); err != nil {
			validateErrs := err.(validator.ValidationErrors)
			response.WriteJson(&w, http.StatusBadRequest, response.ValidationError(validateErrs))
			return
		}

		if err != nil {
			response.WriteJson(&w, http.StatusBadRequest, response.GeneralError(err))
			return
		}

		_, err = storage.UpdateStudent(student.Id, student.Name, student.Email, student.Age)

		if err != nil {
			if err == sql.ErrNoRows {
				response.WriteJson(&w, http.StatusNotFound, response.GeneralError((fmt.Errorf("no record with id %d", student.Id))))
			} else {
				response.WriteJson(&w, http.StatusInternalServerError, response.GeneralError(err))
			}
			return
		}

		response.WriteJson(&w, http.StatusOK, student)
	}
}

func Delete(storage storage.Storage) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("id")

		slog.Info("deleting student with id", slog.String("id", id))

		studentId, err := strconv.Atoi(id)
		if err != nil {
			response.WriteJson(&w, http.StatusBadRequest, response.GeneralError(err))
			return
		}

		err = storage.DeleteStudent(int64(studentId))

		if err != nil {
			if err == sql.ErrNoRows {
				response.WriteJson(&w, http.StatusNotFound, response.GeneralError((fmt.Errorf("no record with id %d", studentId))))
			} else {
				response.WriteJson(&w, http.StatusInternalServerError, response.GeneralError(err))
			}
			return
		}

		response.WriteJson(&w, http.StatusNoContent, id)
	}
}
