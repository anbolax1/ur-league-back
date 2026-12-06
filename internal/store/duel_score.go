package store

import "context"

// GetDuelScore возвращает сырое состояние ручного табло дуэли.
func (s *Store) GetDuelScore(ctx context.Context) ([]byte, error) {
	var data []byte
	err := s.Pool.QueryRow(ctx, `SELECT data FROM duel_score WHERE id = 1`).Scan(&data)
	return data, err
}

func (s *Store) SetDuelScore(ctx context.Context, data []byte) error {
	_, err := s.Pool.Exec(ctx, `UPDATE duel_score SET data = $1, updated_at = now() WHERE id = 1`, string(data))
	return err
}
