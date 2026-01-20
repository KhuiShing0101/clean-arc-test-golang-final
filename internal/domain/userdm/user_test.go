package userdm

import (
	"testing"
	"time"
)

func TestUser(t *testing.T) {
	t.Run("CanBorrow", func(t *testing.T) {
		u := NewUser("田中太郎", "tanaka@example.com")

		if !u.CanBorrow() {
			t.Error("新規ユーザーは本を借りられるべきです")
		}

		if u.name != "田中太郎" {
			t.Errorf("名前は '田中太郎' であるべきですが、'%s' でした", u.name)
		}
		if u.email != "tanaka@example.com" {
			t.Errorf("メールは 'tanaka@example.com' であるべきですが、'%s' でした", u.email)
		}
		if u.status != UserStatusActive {
			t.Errorf("ステータスは 'active' であるべきですが、'%s' でした", u.status)
		}
		if u.currentLoanCount != 0 {
			t.Errorf("貸出数は 0 であるべきですが、%d でした", u.currentLoanCount)
		}
	})

	t.Run("BorrowBook", func(t *testing.T) {
		u := NewUser("田中太郎", "tanaka@example.com")

		u2, err := u.BorrowBook()
		if err != nil {
			t.Fatalf("本の借入に失敗しました: %v", err)
		}

		if u2.currentLoanCount != 1 {
			t.Errorf("貸出数は 1 であるべきですが、%d でした", u2.currentLoanCount)
		}

		// 元のユーザーは変更されないべき（不変性）
		if u.currentLoanCount != 0 {
			t.Error("元のユーザーは変更されないべきです")
		}
	})

	t.Run("CannotBorrowWhenSuspended", func(t *testing.T) {
		userID, err := NewUserID("12345678")
		if err != nil {
			t.Fatal(err)
		}

		// 停止中のユーザーを再構築
		u := ReconstructUser(
			userID,
			"田中太郎",
			"tanaka@example.com",
			UserStatusSuspended,
			0,
			0,
			time.Now(),
		)

		if u.CanBorrow() {
			t.Error("停止中のユーザーは本を借りられないべきです")
		}
	})

	t.Run("CannotBorrowAtMaxLimit", func(t *testing.T) {
		userID, err := NewUserID("12345678")
		if err != nil {
			t.Fatal(err)
		}

		// 最大貸出数のユーザーを再構築
		u := ReconstructUser(
			userID,
			"田中太郎",
			"tanaka@example.com",
			UserStatusActive,
			MaxLoans, // 上限に達している
			0,
			time.Now(),
		)

		if u.CanBorrow() {
			t.Error("最大貸出数に達したユーザーは本を借りられないべきです")
		}
	})

	t.Run("CannotBorrowWithOverdueFees", func(t *testing.T) {
		userID, err := NewUserID("12345678")
		if err != nil {
			t.Fatal(err)
		}

		// 延滞料金があるユーザーを再構築
		u := ReconstructUser(
			userID,
			"田中太郎",
			"tanaka@example.com",
			UserStatusActive,
			0,
			10.50, // 延滞料金あり
			time.Now(),
		)

		if u.CanBorrow() {
			t.Error("延滞料金があるユーザーは本を借りられないべきです")
		}
	})

	t.Run("FeeManagement", func(t *testing.T) {
		u := NewUser("田中太郎", "tanaka@example.com")

		u2, err := u.AddOverdueFee(5.00)
		if err != nil {
			t.Fatalf("延滞料金の追加に失敗しました: %v", err)
		}

		if u2.overdueFees != 5.00 {
			t.Errorf("延滞料金は 5.00 であるべきですが、%.2f でした", u2.overdueFees)
		}

		// 負の料金をテスト
		_, err = u.AddOverdueFee(-1.00)
		if err == nil {
			t.Error("負の料金に対してエラーが期待されました")
		}
	})

	t.Run("Immutability", func(t *testing.T) {
		userID, err := NewUserID("12345678")
		if err != nil {
			t.Fatal(err)
		}
		u := ReconstructUser(
			userID,
			"田中太郎",
			"tanaka@example.com",
			UserStatusActive,
			2,
			0,
			time.Now(),
		)

		// ReturnBookの不変性をテスト
		u2, err := u.ReturnBook()
		if err != nil {
			t.Fatalf("本の返却に失敗しました: %v", err)
		}

		if u2.currentLoanCount != 1 {
			t.Errorf("貸出数は 1 であるべきですが、%d でした", u2.currentLoanCount)
		}

		// 元のユーザーは変更されないべき
		if u.currentLoanCount != 2 {
			t.Error("元のユーザーは変更されないべきです")
		}
	})
}