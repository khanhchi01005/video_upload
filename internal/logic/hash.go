package logic 
import(
	"context"
	"golang.org/x/crypto/bcrypt"
	"log"
	"errors"
)

const (
	Cost int = 10 
)
type Hash interface{
	Hash(ctx context.Context, password string) (string, error )
	IsHashEqual(ctx context.Context, password string, hashed string) (bool, error)
}

type hash struct{
	cost int 
}

func NewHash(cost int) Hash{
	return &hash{
		cost: Cost, 
	}
}

func(h *hash) Hash(ctx context.Context, password string) (string, error ){
	hashed, err := bcrypt.GenerateFromPassword([]byte(password), h.cost)
	if err != nil {
		log.Printf("failed to hash password")
		return "", err 
	}

	return string(hashed), nil
}

func(h *hash) IsHashEqual(ctx context.Context, password string, hashed string) (bool, error){
	if err := bcrypt.CompareHashAndPassword([]byte(hashed), []byte(password)); err != nil {
		if errors.Is(err, bcrypt.ErrMismatchedHashAndPassword) {
			return false, nil
		}

		log.Printf("password is incorrect %v", err)
		return false, err 
	}

	return true, nil
}
