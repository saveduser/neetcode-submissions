func isAnagram(s string, t string) bool {
	if len(s)!=len(t){
		return false
	}
	m1:=make(map[rune]int)
	m2:=make(map[rune]int)

	for _,r:= range s{
		if count,exists:=m1[r];exists{
			m1[r]=count+1
		}else{
			m1[r]=1
		}
	}
	for _,r:= range t{
		if count,exists:=m2[r];exists{
			m2[r]=count+1
		}else{
			m2[r]=1
		}
	}
	for k,v:=range m1{
		 count, exists:=m2[k]; 
		 if !exists{
			return false
		}
		if count!=v{
			return false
		}
	}
	return true
}
