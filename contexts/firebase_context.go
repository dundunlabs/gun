package contexts

import (
	"context"

	"firebase.google.com/go/auth"
)

type firebaseAuthKey struct{}

func ContextWithFirebaseAuth(ctx context.Context, auth *auth.Client) context.Context {
	return context.WithValue(ctx, firebaseAuthKey{}, auth)
}

func FirebaseAuthFromContext(ctx context.Context) *auth.Client {
	return ctx.Value(firebaseAuthKey{}).(*auth.Client)
}
