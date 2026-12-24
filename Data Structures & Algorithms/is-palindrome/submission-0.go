func isPalindrome(str string) bool {
	sarr:=strings.Split(str," ")
	s:=strings.ToLower(strings.Join(sarr,""))
	var sb strings.Builder
	sb.Grow(len(s))
	for _,r:=range s{
		if unicode.IsLetter(r) || unicode.IsNumber(r){
			sb.WriteRune(unicode.ToLower(r))
		}
	}
	s=sb.String()
	i:=0
	j:=len(s)-1
	for i<j{
		if(s[i]!=s[j]){
			return false
		}
		i++
		j--
	}
	return true
}
