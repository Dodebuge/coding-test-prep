package transfer

import "errors"

// MaxBalance는 계좌 하나에 넣을 수 있는 최대 금액이다.
const MaxBalance = 1_000_000

// 아래 에러는 만들어져 있다. 상황에 맞는 것을 그대로 반환하면 된다.
var (
	ErrInvalidAmount = errors.New("금액은 1원 이상이어야 합니다")
	ErrInsufficient  = errors.New("잔액이 부족합니다")
	ErrLimitExceeded = errors.New("최대 잔액을 넘습니다")
)

// Withdraw는 balance에서 amount를 뺀 새 잔액을 반환한다.
// 실패하면 원래 balance와 에러를 반환한다.
func Withdraw(balance, amount int) (int, error) {
	res := balance - amount
	if balance < amount {
		return balance, ErrInsufficient
	}
	if amount > MaxBalance {
		return balance, ErrLimitExceeded
	}
	if amount <= 0 {
		return balance, ErrInvalidAmount
	}

	return res, nil
}

// Transfer는 from에서 to로 amount를 옮기고 (새 from, 새 to, 에러)를 반환한다.
// 실패하면 원래 from, 원래 to와 에러를 반환한다.
// 출금은 Withdraw를 불러서 처리한다.
func Transfer(from, to, amount int) (int, int, error) {
	newFrom, err := Withdraw(from, amount)
	if err != nil {
		return from, to, err
	}
	newTo := to + amount
	if newTo > MaxBalance {
		return from, to, ErrLimitExceeded
	}
	return newFrom, newTo, nil
}
