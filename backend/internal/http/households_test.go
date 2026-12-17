package httpapi_test

import (
	"testing"

	"roomies/internal/http/api"
)

func TestHouseholdOnboarding(t *testing.T) {
	f := newFlat(t, "Anna")
	admin := f.clients[0]

	var inv api.Invite
	admin.do("POST", f.path+"/invites", obj{"maxUses": 1, "expiresInDays": 2}, 201, &inv)
	if inv.Url != "https://wg.example.com/join/"+inv.Token {
		t.Errorf("invite url = %s", inv.Url)
	}
	var preview api.InvitePreview
	f.anonymous().do("GET", "/invites/"+inv.Token, nil, 200, &preview)
	if preview.HouseholdName != "WG" {
		t.Errorf("preview = %+v", preview)
	}
	f.anonymous().fails("POST", "/invites/"+inv.Token+"/accept", nil, 401, "unauthenticated")
	admin.fails("POST", "/invites/"+inv.Token+"/accept", nil, 409, "already_member")

	ben := f.register("Ben")
	var h api.Household
	ben.do("POST", "/invites/"+inv.Token+"/accept", nil, 201, &h)
	if len(h.Members) != 2 || h.Members[1].DisplayName != "Ben" || h.Members[1].Role != api.RoleMember || h.Today.String() != "2026-03-02" {
		t.Errorf("household = %+v", h)
	}
	// The single use is spent (the failed attempt above must not count).
	f.register("Cem").fails("POST", "/invites/"+inv.Token+"/accept", nil, 404, "invite_invalid")
	f.anonymous().fails("GET", "/invites/"+inv.Token, nil, 404, "invite_invalid")

	admin.do("POST", f.path+"/invites", obj{"expiresInDays": 2}, 201, &inv)
	f.advanceDays(3)
	f.anonymous().fails("GET", "/invites/"+inv.Token, nil, 404, "invite_invalid")

	ben.fails("POST", f.path+"/invites", obj{}, 403, "forbidden")
	admin.fails("POST", f.path+"/invites", obj{"maxUses": 0}, 400, "invalid_request")
}

func TestHouseholdUpdate(t *testing.T) {
	f := newFlat(t, "Anna", "Ben")
	var h api.Household
	f.clients[0].do("PATCH", f.path, obj{"name": "Villa", "timezone": "Pacific/Auckland"}, 200, &h)
	if h.Name != "Villa" || h.Today.String() != "2026-03-03" {
		t.Errorf("household = %+v", h)
	}
	f.clients[0].fails("PATCH", f.path, obj{"timezone": "Mars/Base"}, 400, "invalid_request")
	f.clients[1].fails("PATCH", f.path, obj{"name": "x"}, 403, "forbidden")
	f.clients[0].fails("POST", "/households", obj{"name": ""}, 400, "invalid_request")
}

func TestMoveOutAndRoles(t *testing.T) {
	f := newFlat(t, "Anna", "Ben")
	anna, ben := f.clients[0], f.clients[1]
	member := func(i int) string { return f.path + "/members/" + f.members[i].String() }

	anna.fails("PATCH", member(0), obj{"role": "member"}, 409, "last_admin")
	anna.fails("PATCH", member(0), obj{"leftAt": "2026-04-01"}, 409, "last_admin")
	anna.fails("PATCH", member(1), obj{"leftAt": "2026-03-01"}, 400, "invalid_request")
	anna.fails("PATCH", member(1), obj{"role": "king"}, 400, "invalid_request")
	ben.fails("PATCH", member(1), obj{"role": "admin"}, 403, "forbidden")

	var m api.Member
	anna.do("PATCH", member(1), obj{"role": "admin", "leftAt": "2026-03-05"}, 200, &m)
	if m.Role != api.RoleAdmin || !m.Active {
		t.Errorf("member = %+v", m)
	}
	ben.do("GET", f.path, nil, 200, nil)
	f.advanceDays(3) // left_at is exclusive: on this day Ben no longer lives here
	ben.fails("GET", f.path, nil, 403, "forbidden")
	var me api.Me
	ben.do("GET", "/me", nil, 200, &me)
	if len(me.Households) != 0 {
		t.Errorf("Ben still sees %+v", me.Households)
	}

	// Moving back in creates a new membership, after which the old one is history.
	var inv api.Invite
	anna.do("POST", f.path+"/invites", obj{}, 201, &inv)
	var h api.Household
	ben.do("POST", "/invites/"+inv.Token+"/accept", nil, 201, &h)
	if len(h.Members) != 3 || h.Members[1].Active || !h.Members[2].Active {
		t.Errorf("members = %+v", h.Members)
	}
	anna.fails("PATCH", member(1), obj{"leftAt": nil}, 409, "membership_closed")
}

func TestCharacter(t *testing.T) {
	f := newFlat(t, "Anna", "Ben")
	path := f.path + "/members/" + f.members[0].String() + "/character"
	config := obj{"skin": 2, "hair": obj{"style": 3, "color": "#7a4b2a"}, "top": 5, "bottom": 1, "accessory": nil}

	f.clients[0].fails("GET", path, nil, 404, "not_found")
	f.clients[0].do("PUT", path, config, 200, nil)
	var c api.CharacterConfig
	f.clients[1].do("GET", path, nil, 200, &c)
	if c.Skin != 2 || c.Hair.Color != "#7a4b2a" || !c.Accessory.IsNull() {
		t.Errorf("character = %+v", c)
	}
	f.clients[1].fails("PUT", path, config, 403, "forbidden")
	var me api.Me
	f.clients[0].do("GET", "/me", nil, 200, &me)
	if !me.Households[0].HasCharacter {
		t.Error("hasCharacter is false")
	}

	config["hair"] = obj{"style": 3, "color": "red"}
	f.clients[0].fails("PUT", path, config, 400, "invalid_request")
	config["hair"] = obj{"style": 100, "color": "#7a4b2a"}
	f.clients[0].fails("PUT", path, config, 400, "invalid_request")
}

func TestInvitesEndWithTheRightsOfTheAdmin(t *testing.T) {
	for name, change := range map[string]obj{"moved out": {"leftAt": "2026-03-02"}, "demoted": {"role": "member"}} {
		t.Run(name, func(t *testing.T) {
			f := newFlat(t, "Anna", "Ben")
			f.clients[0].do("PATCH", f.path+"/members/"+f.members[1].String(), obj{"role": "admin"}, 200, nil)
			var inv api.Invite
			f.clients[1].do("POST", f.path+"/invites", obj{}, 201, &inv)
			f.anonymous().do("GET", "/invites/"+inv.Token, nil, 200, nil)

			f.clients[0].do("PATCH", f.path+"/members/"+f.members[1].String(), change, 200, nil)
			f.anonymous().fails("GET", "/invites/"+inv.Token, nil, 404, "invite_invalid")
			f.register("Cem").fails("POST", "/invites/"+inv.Token+"/accept", nil, 404, "invite_invalid")
		})
	}
}

func TestInvalidCharacters(t *testing.T) {
	e := newEnv(t)
	anna := e.register("Anna")
	for _, name := range []string{"An\x00na", "An\nna", "\x1b[31mAnna"} {
		anna.fails("PATCH", "/me", obj{"displayName": name}, 400, "invalid_request")
	}
	e.anonymous().fails("POST", "/auth/login", obj{"email": "a\x00@example.com", "password": "x"}, 400, "invalid_request")
}
