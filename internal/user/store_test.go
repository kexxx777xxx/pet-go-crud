package user

import (
	"cmp"
	"reflect"
	"slices"
	"testing"
)

const (
	UserEmail = "foo@foo.com"
	UserName  = "foo"
)

func TestStore_Create(t *testing.T) {
	type args struct {
		in UserInput
	}
	tests := []struct {
		name string
		args args
		want User
	}{
		{name: "ok", args: args{in: UserInput{Name: UserName, Email: UserEmail}}, want: User{ID: 1, Name: UserName, Email: UserEmail}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := &Store{
				users: map[int]User{},
			}
			if got := s.Create(tt.args.in); !reflect.DeepEqual(got, tt.want) {
				t.Errorf("Create() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestStore_Delete(t *testing.T) {
	type fields struct {
		users map[int]User
	}
	type args struct {
		id int
	}
	tests := []struct {
		name    string
		fields  fields
		args    args
		wantErr bool
	}{
		{name: "not exists", fields: fields{users: map[int]User{}}, args: args{id: 100500}, wantErr: true},
		{name: "exists", fields: fields{users: map[int]User{1: {ID: 1, Name: UserName, Email: UserEmail}}}, args: args{id: 1}, wantErr: false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := &Store{
				users: tt.fields.users,
			}
			if err := s.Delete(tt.args.id); (err != nil) != tt.wantErr {
				t.Errorf("Delete() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestStore_Get(t *testing.T) {
	type args struct {
		id int
	}
	tests := []struct {
		name    string
		args    args
		want    User
		wantErr bool
	}{
		{name: "not exists", args: args{id: 100500}, want: User{}, wantErr: true},
		{name: "exists", args: args{id: 1}, want: User{ID: 1, Name: UserName, Email: UserEmail}, wantErr: false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := &Store{
				users: map[int]User{1: {ID: 1, Name: UserName, Email: UserEmail}},
			}
			got, err := s.Get(tt.args.id)
			if (err != nil) != tt.wantErr {
				t.Errorf("Get() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("Get() got = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestStore_List(t *testing.T) {
	userMap := map[int]User{
		1: {ID: 1, Name: "faz", Email: "faz@faz.com"},
		2: {ID: 2, Name: "bar", Email: "bar@bar.com"},
		3: {ID: 3, Name: "baz", Email: "baz@baz.com"},
	}
	userList := make([]User, 0, len(userMap))
	for _, u := range userMap {
		userList = append(userList, u)
	}

	slices.SortFunc(userList, func(a, b User) int {
		return cmp.Compare(a.ID, b.ID)
	})

	type fields struct {
		users map[int]User
	}
	tests := []struct {
		name   string
		fields fields
		want   []User
	}{
		{name: "full list", fields: fields{users: userMap}, want: userList},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := &Store{
				users: tt.fields.users,
			}
			if got := s.List(); !reflect.DeepEqual(got, tt.want) {
				t.Errorf("List() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestStore_Update(t *testing.T) {
	userMap := map[int]User{
		1: {ID: 1, Name: "faz", Email: "faz@faz.com"},
		2: {ID: 2, Name: "bar", Email: "bar@bar.com"},
		3: {ID: 3, Name: "baz", Email: "baz@baz.com"},
	}

	userInput := UserInput{
		Name:  UserName,
		Email: UserEmail,
	}
	type args struct {
		id int
		in UserInput
	}
	tests := []struct {
		name    string
		users   map[int]User
		args    args
		want    User
		wantErr bool
	}{
		{name: "not exists", users: userMap, args: args{id: 100500, in: userInput}, want: User{}, wantErr: true},
		{name: "exists", users: userMap, args: args{id: 1, in: userInput}, want: User{ID: 1, Name: UserName, Email: UserEmail}, wantErr: false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := &Store{
				users: tt.users,
			}
			got, err := s.Update(tt.args.id, tt.args.in)
			if (err != nil) != tt.wantErr {
				t.Errorf("Update() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("Update() got = %v, want %v", got, tt.want)
			}
		})
	}
}
