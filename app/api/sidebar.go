package api

import (
	"net/http"

	"github.com/titpetric/task-ui/app/model"
	"github.com/titpetric/task-ui/internal/access"
)

// SidebarRequest is the Sidebar settings page's form: the links in order,
// and whether each one is shown. A link the map leaves out keeps its flag.
type SidebarRequest struct {
	Items []string        `json:"items"`
	Shown map[string]bool `json:"shown"`
}

// saveSidebar writes the reader's own order of the sidebar and answers its rows.
func (h *Handlers) saveSidebar(w http.ResponseWriter, r *http.Request) {
	user := access.UserFrom(r.Context())
	if user == nil {
		fail(w, http.StatusUnauthorized, "a sidebar belongs to a user")
		return
	}
	if h.opts.Sidebar == nil {
		fail(w, http.StatusNotFound, "this instance keeps no sidebar")
		return
	}
	var req SidebarRequest
	if err := readJSON(r, &req); err != nil {
		fail(w, http.StatusBadRequest, err.Error())
		return
	}
	if len(req.Items) == 0 {
		fail(w, http.StatusBadRequest, "the sidebar takes the links in the order to list them")
		return
	}
	rows, err := h.opts.Sidebar.ListFor(r.Context(), user.ID)
	if err != nil {
		failErr(w, err)
		return
	}
	// The switch says what is shown; the table stores what is hidden. A
	// row the request did not name keeps the flag it had, so the rows
	// start from what the table holds and the request overlays it.
	hidden := make(map[string]bool, len(rows))
	for _, row := range rows {
		hidden[row.Href] = row.Hidden
	}
	for href, shown := range req.Shown {
		hidden[href] = !shown
	}
	if err := h.opts.Sidebar.OrderFor(r.Context(), user.ID, req.Items, hidden); err != nil {
		failErr(w, err)
		return
	}
	rows, err = h.opts.Sidebar.ListFor(r.Context(), user.ID)
	if err != nil {
		failErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"sidebar": sidebarViews(rows)})
}

// SidebarView is one row of the sidebar as the API answers it.
type SidebarView struct {
	Kind     string `json:"kind"`
	Href     string `json:"href"`
	Title    string `json:"title"`
	Icon     string `json:"icon"`
	Position int64  `json:"position"`
	Hidden   bool   `json:"hidden"`
	Rule     string `json:"rule,omitempty"`
}

// sidebarViews answers the rows by link, without an identifier.
func sidebarViews(rows []model.Sidebar) []SidebarView {
	out := make([]SidebarView, 0, len(rows))
	for _, row := range rows {
		out = append(out, SidebarView{
			Kind: row.Kind, Href: row.Href, Title: row.Title, Icon: row.Icon,
			Position: row.Position, Hidden: row.Hidden, Rule: row.Rule,
		})
	}
	return out
}

// listSidebar answers the sidebar's rows as the reader ordered them.
func (h *Handlers) listSidebar(w http.ResponseWriter, r *http.Request) {
	if h.opts.Sidebar == nil {
		writeJSON(w, http.StatusOK, map[string]any{"sidebar": []SidebarView{}})
		return
	}
	user := access.UserFrom(r.Context())
	if user == nil {
		fail(w, http.StatusUnauthorized, "a sidebar belongs to a user")
		return
	}
	rows, err := h.opts.Sidebar.ListFor(r.Context(), user.ID)
	if err != nil {
		failErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"sidebar": sidebarViews(rows)})
}
