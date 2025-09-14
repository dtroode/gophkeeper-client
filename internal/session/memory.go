package session

type InMemory struct {
	access  string
	refresh string
	mk      []byte
}

func NewInMemory() *InMemory {
	return &InMemory{}
}

func (s *InMemory) GetAccessToken() string  { return s.access }
func (s *InMemory) GetRefreshToken() string { return s.refresh }
func (s *InMemory) GetMasterKey() []byte    { return s.mk }
func (s *InMemory) SetTokens(a, r string)   { s.access, s.refresh = a, r }
func (s *InMemory) SetMasterKey(k []byte)   { s.mk = k }
