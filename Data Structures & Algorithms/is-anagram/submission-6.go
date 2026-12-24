func isAnagram(s string, t string) bool {
	if len(s)!=len(t){
		return false
	}
	m1:=make(map[rune]int)

	for _,r:= range s{
		if count,exists:=m1[r];exists{
			m1[r]=count+1
		}else{
			m1[r]=1
		}
	}
	for _,r:= range t{
		count,exists:=m1[r];
		if !exists{
			return false
		}
		m1[r]=count-1
	}
	for _,v:=range m1{
		if v!=0{
			return false
		}
	}
	return true
}
