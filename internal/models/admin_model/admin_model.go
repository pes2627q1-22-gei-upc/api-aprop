// Package admin_model holds the models of the admin webapp (moderators, US #332).
package admin_model

import "github.com/jackc/pgx/v5/pgtype"

// Account states (AccountStates.Name). Only Active accounts can use the API as moderators.
const AccountStateActive = "Active"

// Admin is a user with the moderator role (Users.IsAdmin) that can use the admin webapp. GET /admin/me returns it.
type Admin struct {
	ID             pgtype.UUID `json:"id"`
	Username       string      `json:"username"`
	Name           string      `json:"name"`
	Email          string      `json:"email"`
	ProfilePicture string      `json:"profile-picture"`
	AccountState   string      `json:"account-state"`
	IsAdmin        bool        `json:"is-admin"`
}
