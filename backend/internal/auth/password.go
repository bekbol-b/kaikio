package auth

import (
	"strings"
	"unicode/utf8"
)

const (
	MinPasswordRunes = 8
	// bcrypt ignores everything after 72 bytes, so a longer password would
	// silently match any password with the same first 72 bytes.
	MaxPasswordBytes = 72
)

// ValidatePassword returns "" for an acceptable password, or the i18n error
// code that explains what's wrong with it.
func ValidatePassword(password, email string) string {
	if utf8.RuneCountInString(password) < MinPasswordRunes {
		return "password_short"
	}
	if len(password) > MaxPasswordBytes {
		return "password_long"
	}
	p := strings.ToLower(password)
	email = strings.ToLower(strings.TrimSpace(email))
	if email != "" {
		local, _, _ := strings.Cut(email, "@")
		if p == email || (utf8.RuneCountInString(local) >= 4 && strings.Contains(p, local)) {
			return "password_like_email"
		}
	}
	if isCommon(p) {
		return "password_common"
	}
	return ""
}

// isCommon catches the passwords people try first: a known list, one
// repeated character, and runs like 12345678 or abcdefgh.
func isCommon(p string) bool {
	if commonPasswords[p] {
		return true
	}
	runes := []rune(p)
	same, up, down := true, true, true
	for i := 1; i < len(runes); i++ {
		d := runes[i] - runes[i-1]
		same = same && d == 0
		up = up && d == 1
		down = down && d == -1
	}
	return same || up || down
}

// Most common passwords from public leak lists, plus local ones: Russian
// keyboard runs, transliterated "password", Kyrgyz and Bishkek words.
var commonPasswords = func() map[string]bool {
	m := map[string]bool{}
	for _, p := range strings.Fields(`
		password password1 password12 password123 passw0rd p@ssw0rd p@ssword
		qwertyui qwerty12 qwerty123 qwerty1234 qwertyuiop 1q2w3e4r 1q2w3e4r5t
		1qaz2wsx 1qazxsw2 zaq12wsx zaq1zaq1 qazwsxedc asdfghjk asdfghjkl
		zxcvbnm1 zxcvbnma 11111111 00000000 12341234 12121212 11223344
		123123123 147258369 159753456 987654321 123456789 1234567890
		87654321 12344321 password! iloveyou iloveyou1 sunshine princess
		football baseball welcome welcome1 monkey123 dragon123 superman
		letmein1 trustno1 starwars computer michael1 master123 admin123
		administrator internet whatever freedom1 shadow12 abcd1234 abc12345
		aa123456 a1234567 q1234567 qwer1234 1234qwer 1234abcd test1234
		changeme secret12 default1 samsung1 google12 instagram whatsapp
		йцукенгш йцукенгшщз йцукен123 фывапрол ячсмитьб пароль123 парольпароль
		parol123 parolparol privet123 privetik lubov123 lyubov123 kotik123
		kaikio123 kaikiokaikio bishkek1 bishkek123 бишкек123 kyrgyzstan
		kyrgyzstan1 kirgizia kyrgyz123
	`) {
		m[p] = true
	}
	return m
}()
