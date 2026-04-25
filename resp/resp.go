package resp

import (
	"errors"
	"fmt"
	"strconv"
)


//this is for bulkstring and array where we get how much do I need read
//eg *3r/n/
//here we need to extract that 3 i suppose
func decodeLength(data[] byte)(int,int){
	pos, length := 0, 0
	for pos = range data {
		b := data[pos]
		if !(b >= '0' && b <= '9') {
			return length, pos + 2
		}
		length = length*10 + int(b-'0')
	}
	return 0, 0
}

func readSimpleString(data[] byte)(string,int,error){
	if len(data) == 0  {
		return "", 0, fmt.Errorf("invalid simple string")
	}
	pos := 1
	for{
		if(data[pos] == '\r' && data[pos+1] == '\n'){
			break;
			
		}
		pos++
	}
	return string(data[1:pos]),pos+2,nil
}

func readInteger(data[] byte)(int,int,error){
	pos := 1
	for{
		if(data[pos] == '\r' && data[pos+1] == '\n'){
			value := string(data[1:pos])
			n,_ := strconv.Atoi(value)
			return n,pos+2,nil			
		}
		pos++
	}
}

func readError(data []byte) (string, int, error) {
	return readSimpleString(data)
}


func readBulkString(data[] byte)(*string,int,error){
	l,pos := decodeLength(data)
	if l == -1{
		return nil,pos+l+2,nil
	}
	val := string(data[pos:pos+l])
	return &val,pos+l+2,nil
}

func readArray(data[] byte)(any,int,error){
	pos := 1
	count,delta := decodeLength(data)
	if count == 0{
		return []any{},pos,nil
	}
	pos += delta
	var elems []any = make([]any,count)
	for i := 0; i < count; i++{
		elem,n,err := DecodeOne(data[pos:])
		if err != nil{
			return nil,0,err
		}
		elems[i] = elem
		pos += n
		
	}
	return elems,pos,nil

}



func DecodeOne(data []byte)(any,int,error){
	if data[0] == 0{
		return nil,0,errors.New("No data")
	}
	switch data[0]{
	case '+':
		return readSimpleString(data)

	case ':':
		//integer
		return readInteger(data)

	case '$':
		//Bulkstring
		return readBulkString(data)

	case '*':
		//array
		return readArray(data)

	case '_':
		//error
		readError(data)


	}
	return nil,0,fmt.Errorf("unknown type: %c", data[0])
}

func Decode(data []byte) (interface{}, error) {
	if len(data) == 0 {
		return nil, errors.New("no data")
	}
	value, _, err := DecodeOne(data)
	return value, err
}