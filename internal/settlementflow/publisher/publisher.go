package publisher

type TemporaryError struct{}

func (TemporaryError) Error() string { return "publisher temporarily unavailable" }

type Sender struct{ Calls, Receipts int }

func (p *Sender) Send() error {
	p.Calls++
	p.Receipts++
	if p.Calls == 1 {
		return TemporaryError{}
	}
	return nil
}
