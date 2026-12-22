package profile

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/char2cs/crowbar/api/internal/api/route/response"
	terminalaccess "github.com/char2cs/crowbar/api/internal/app/access/terminal"
	"github.com/char2cs/crowbar/api/internal/app/model/terminalview"
)

func createProfile(editor terminalaccess.ProfileEditor) gin.HandlerFunc {
	return func(c *gin.Context) {
		var view terminalview.ProfileView
		if err := c.ShouldBindJSON(&view); err != nil {
			response.WriteErr(c, http.StatusBadRequest, err.Error())
			return
		}
		created, err := editor.Create(c.Request.Context(), view)
		if err != nil {
			response.Fail(c, err)
			return
		}
		response.WriteQueryWithStatus(c, http.StatusCreated, created)
	}
}

func updateProfile(
	profiles terminalaccess.Profiles,
	editor terminalaccess.ProfileEditor,
) gin.HandlerFunc {
	return func(c *gin.Context) {
		id := paramID(c)
		if _, err := profiles.Profile(c.Request.Context(), id); err != nil {
			response.Fail(c, err)
			return
		}
		var view terminalview.ProfileView
		if err := c.ShouldBindJSON(&view); err != nil {
			response.WriteErr(c, http.StatusBadRequest, err.Error())
			return
		}
		view.ID = id
		updated, err := editor.Update(c.Request.Context(), view)
		if err != nil {
			response.Fail(c, err)
			return
		}
		response.WriteQueryOK(c, updated)
	}
}

func deleteProfile(
	profiles terminalaccess.Profiles,
	editor terminalaccess.ProfileEditor,
) gin.HandlerFunc {
	return func(c *gin.Context) {
		id := paramID(c)
		if _, err := profiles.Profile(c.Request.Context(), id); err != nil {
			response.Fail(c, err)
			return
		}
		if err := editor.Delete(c.Request.Context(), id); err != nil {
			response.Fail(c, err)
			return
		}
		response.WriteNoContent(c)
	}
}
