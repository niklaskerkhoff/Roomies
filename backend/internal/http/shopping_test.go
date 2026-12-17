package httpapi_test

import (
	"slices"
	"testing"

	"github.com/google/uuid"

	"roomies/internal/http/api"
)

func TestShoppingList(t *testing.T) {
	f := newFlat(t, "Anna", "Ben")
	anna, ben := f.clients[0], f.clients[1]
	path := f.path + "/shopping"
	var milk, bread api.ShoppingItem
	anna.do("POST", path, obj{"name": " Milch ", "quantity": "2 l"}, 201, &milk)
	anna.do("POST", path, obj{"name": "Brot", "quantity": "  "}, 201, &bread)
	if milk.Name != "Milch" || milk.Quantity.MustGet() != "2 l" || !bread.Quantity.IsNull() || milk.AddedBy != f.members[0] {
		t.Errorf("items = %+v, %+v", milk, bread)
	}
	anna.fails("POST", path, obj{"name": ""}, 400, "invalid_request")

	list := func() (names []string, suggestions []string) {
		var l api.ShoppingList
		ben.do("GET", path, nil, 200, &l)
		for _, i := range l.Items {
			names = append(names, i.Name)
		}
		return names, l.Suggestions
	}

	ben.do("PATCH", path+"/"+milk.Id.String(), obj{"checked": true}, 200, &milk)
	if milk.CheckedBy.MustGet() != f.members[1] || !milk.CheckedAt.MustGet().Equal(f.now) {
		t.Errorf("checked item = %+v", milk)
	}
	anna.do("PATCH", path+"/"+milk.Id.String(), obj{"checked": true, "quantity": nil}, 200, &milk)
	if milk.CheckedBy.MustGet() != f.members[1] || !milk.Quantity.IsNull() {
		t.Errorf("item checked twice = %+v", milk)
	}
	if names, _ := list(); !slices.Equal(names, []string{"Brot", "Milch"}) {
		t.Errorf("open items must come first: %v", names)
	}

	// Checked items vanish after 24 hours, but are suggested until they are needed again.
	f.advanceDays(1)
	names, suggestions := list()
	if !slices.Equal(names, []string{"Brot"}) || !slices.Equal(suggestions, []string{"Milch"}) {
		t.Errorf("a day later: %v, suggestions %v", names, suggestions)
	}
	anna.do("POST", path, obj{"name": "milch"}, 201, nil)
	if _, suggestions := list(); len(suggestions) != 0 {
		t.Errorf("suggestions = %v", suggestions)
	}

	anna.do("PATCH", path+"/"+milk.Id.String(), obj{"checked": false}, 200, &milk)
	if !milk.CheckedAt.IsNull() || !milk.CheckedBy.IsNull() {
		t.Errorf("unchecked item = %+v", milk)
	}
	ben.do("DELETE", path+"/"+bread.Id.String(), nil, 204, nil)
	ben.fails("DELETE", path+"/"+bread.Id.String(), nil, 404, "not_found")
	ben.fails("PATCH", path+"/"+uuid.NewString(), obj{"checked": true}, 404, "not_found")
}
