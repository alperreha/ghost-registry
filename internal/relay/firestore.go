package relay

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"time"

	"cloud.google.com/go/firestore"
	"google.golang.org/api/iterator"
	"google.golang.org/api/option"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type firestoreStore struct{ *firestore.Client }

func openStore(cfg Config) (store, error) {
	if cfg.Demo {
		return newDemoStore(), nil
	}
	var opts []option.ClientOption
	if raw := os.Getenv("FIREBASE_SERVICE_ACCOUNT_JSON"); raw != "" {
		var account struct {
			Project string `json:"project_id"`
			Type    string `json:"type"`
		}
		if json.Unmarshal([]byte(raw), &account) != nil || account.Type != "service_account" || account.Project != cfg.Project {
			return nil, errors.New("expected a service account JSON for FIREBASE_PROJECT_ID")
		}
		opts = append(opts, option.WithAuthCredentialsJSON(option.ServiceAccount, []byte(raw)))
	}
	db, err := firestore.NewClient(context.Background(), cfg.Project, opts...)
	if err != nil {
		return nil, err
	}
	return &firestoreStore{db}, nil
}

func (f *firestoreStore) name(ctx context.Context, uid string) (string, error) {
	doc, err := f.Collection("users").Doc(uid).Get(ctx)
	if status.Code(err) == codes.NotFound {
		return "", nil
	}
	if err != nil {
		return "", err
	}
	var account struct {
		Name string `firestore:"username"`
	}
	if err = doc.DataTo(&account); err != nil {
		return "", err
	}
	return account.Name, nil
}

func (f *firestoreStore) register(ctx context.Context, uid, name string) error {
	// Two create-only writes in one atomic transaction enforce uniqueness in
	// both directions. Authentication owns email and provider data.
	err := f.RunTransaction(ctx, func(_ context.Context, tx *firestore.Transaction) error {
		if err := tx.Create(f.Collection("users").Doc(uid), map[string]any{"username": name, "createdAt": firestore.ServerTimestamp}); err != nil {
			return err
		}
		return tx.Create(f.Collection("usernames").Doc(name), map[string]any{"uid": uid})
	})
	if status.Code(err) == codes.AlreadyExists {
		return errTaken
	}
	return err
}

func decode(snap *firestore.DocumentSnapshot, err error) (connection, error) {
	var c connection
	if status.Code(err) == codes.NotFound {
		return c, nil
	}
	if err != nil {
		return c, err
	}
	err = snap.DataTo(&c)
	return c, err
}
func (f *firestoreStore) get(ctx context.Context, name string) (connection, error) {
	return decode(f.Collection("connections").Doc(name).Get(ctx))
}
func (f *firestoreStore) change(ctx context.Context, name string, apply mutation) error {
	ref := f.Collection("connections").Doc(name)
	return f.RunTransaction(ctx, func(_ context.Context, tx *firestore.Transaction) error {
		current, err := decode(tx.Get(ref))
		if err != nil {
			return err
		}
		next, err := apply(current)
		if err != nil {
			return err
		}
		if next.ID == "" {
			return tx.Delete(ref)
		}
		return tx.Set(ref, next)
	})
}
func (f *firestoreStore) list(ctx context.Context) ([]connection, error) {
	docs := f.Collection("connections").Where("expires", ">", time.Now().Unix()).Documents(ctx)
	defer docs.Stop()
	result := []connection{}
	for {
		doc, err := docs.Next()
		if err == iterator.Done {
			return result, nil
		}
		if err != nil {
			return nil, err
		}
		c, err := decode(doc, nil)
		if err != nil {
			return nil, err
		}
		result = append(result, c)
	}
}
