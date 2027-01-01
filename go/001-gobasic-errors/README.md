# 001. 계좌 이체
- 분야: Go기초 / 언어: Go / 단계: 1 (함수와 에러) / 예상 시간: 20분

## 상황
계좌 사이에 돈을 옮기는 함수를 만든다. 금액이 잘못됐거나 잔액이 부족하면 이유를 에러로 알려야 한다. 실패했을 때 돈이 사라지거나 생기면 안 된다.

## 그림
```
Transfer(from=1000, to=500, amount=300)

  from 1000 ──300──▶ to 500
  from  700          to 800     에러 nil
```

## 알아둘 Go 문법
| | C++ | Go |
|---|---|---|
| 함수 | `int add(int a, int b)` | `func add(a, b int) int` |
| 값 여러 개 반환 | `std::pair`, `std::tuple` | `func f() (int, error)` |
| 변수 선언 | `auto x = 1;` | `x := 1` |
| 실패 알리기 | `throw` | 에러를 마지막 값으로 반환 |
| 에러 없음 | 예외가 안 남 | `nil` |

Go에서는 함수를 부른 쪽이 에러를 바로 확인한다. 아래는 문자열을 숫자로 바꾸는 예다.
```go
n, err := strconv.Atoi("12a")
if err != nil {
    return 0, err // 나를 부른 쪽에 에러를 넘긴다
}
```
`if` 조건에는 괄호를 쓰지 않고, 중괄호는 꼭 쓴다. 선언한 지역 변수를 쓰지 않으면 컴파일 에러가 난다.

## 만들 것
`transfer.go`의 `TODO` 두 곳.

- `Withdraw(balance, amount int) (int, error)`: 출금 뒤 잔액과 에러
- `Transfer(from, to, amount int) (int, int, error)`: 이체 뒤 두 잔액과 에러

## 조건
1. `amount`가 0 이하면 `ErrInvalidAmount`를 반환한다.
2. `amount`가 잔액보다 크면 `ErrInsufficient`를 반환한다. 잔액과 같으면 성공이다.
3. 이체 뒤 받는 쪽 잔액이 `MaxBalance`를 넘으면 `ErrLimitExceeded`를 반환한다. 딱 `MaxBalance`면 성공이다.
4. 여러 조건에 걸리면 번호가 앞선 에러를 반환한다.
5. 실패하면 잔액은 **원래 값 그대로** 반환한다.
6. `Transfer`는 `Withdraw`를 불러서 출금한다.

들어오는 잔액은 항상 0 이상 `MaxBalance` 이하다.

## 예시
| 호출 | 결과 |
|---|---|
| `Withdraw(1000, 300)` | `700, nil` |
| `Withdraw(1000, 1001)` | `1000, ErrInsufficient` |
| `Transfer(1000, 500, 300)` | `700, 800, nil` |
| `Transfer(1000, 999900, 101)` | `1000, 999900, ErrLimitExceeded` |

## 실행 방법
```bash
cd go
go vet ./001-gobasic-errors/
go test -timeout 30s -v ./001-gobasic-errors/
```

## 먼저 생각해 볼 것
1. 출금은 성공했는데 받는 쪽 한도에서 실패하면, 어떤 값을 반환해야 할까?
2. C++ 예외와 달리 에러를 값으로 반환하면 무엇이 좋고 무엇이 불편할까?
