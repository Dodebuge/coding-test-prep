package transfer

import (
	"errors"
	"testing"
)

func TestWithdraw(t *testing.T) {
	tests := []struct {
		name            string
		balance, amount int
		want            int
		wantErr         error
	}{
		{"정상 출금", 1000, 300, 700, nil},
		{"잔액 전부 출금", 1000, 1000, 0, nil},
		{"1원 출금", 1, 1, 0, nil},
		{"잔액보다 1원 많음", 1000, 1001, 1000, ErrInsufficient},
		{"빈 계좌", 0, 1, 0, ErrInsufficient},
		{"0원", 1000, 0, 1000, ErrInvalidAmount},
		{"음수 금액", 1000, -500, 1000, ErrInvalidAmount},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Withdraw(tt.balance, tt.amount)
			if !errors.Is(err, tt.wantErr) {
				t.Errorf("Withdraw(%d, %d) 에러: 기대 %v, 실제 %v", tt.balance, tt.amount, tt.wantErr, err)
			}
			if got != tt.want {
				t.Errorf("Withdraw(%d, %d) 잔액: 기대 %d, 실제 %d", tt.balance, tt.amount, tt.want, got)
			}
		})
	}
}

func TestTransfer(t *testing.T) {
	tests := []struct {
		name             string
		from, to, amount int
		wantFrom, wantTo int
		wantErr          error
	}{
		{"정상 이체", 1000, 500, 300, 700, 800, nil},
		{"전액 이체", 1000, 0, 1000, 0, 1000, nil},
		{"받는 쪽이 딱 최대 잔액", 1000, MaxBalance - 100, 100, 900, MaxBalance, nil},
		{"받는 쪽이 1원 초과", 1000, MaxBalance - 100, 101, 1000, MaxBalance - 100, ErrLimitExceeded},
		{"잔액 부족", 100, 500, 101, 100, 500, ErrInsufficient},
		{"0원", 1000, 500, 0, 1000, 500, ErrInvalidAmount},
		{"음수 금액", 1000, 500, -300, 1000, 500, ErrInvalidAmount},
		{"잔액 부족과 한도 초과가 겹침", 10, MaxBalance, 11, 10, MaxBalance, ErrInsufficient},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			from, to, err := Transfer(tt.from, tt.to, tt.amount)
			if !errors.Is(err, tt.wantErr) {
				t.Errorf("Transfer(%d, %d, %d) 에러: 기대 %v, 실제 %v", tt.from, tt.to, tt.amount, tt.wantErr, err)
			}
			if from != tt.wantFrom || to != tt.wantTo {
				t.Errorf("Transfer(%d, %d, %d) 잔액: 기대 (%d, %d), 실제 (%d, %d)",
					tt.from, tt.to, tt.amount, tt.wantFrom, tt.wantTo, from, to)
			}
		})
	}
}
