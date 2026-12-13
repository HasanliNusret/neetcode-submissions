func isAnagram(s string, t string) bool {
	if len(s)!=len(t){
		return false
	}
	var alphabet [26]int
	for i:=0;i<len(t);i++{
		alphabet[s[i]-'a']++
		alphabet[t[i]-'a']--
	}

	return alphabet==[26]int{}

}
