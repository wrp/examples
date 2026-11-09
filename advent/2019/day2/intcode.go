
package main
import (
	"encoding/csv"
	"fmt"
	"io"
	"log"
	"os"
	"strconv"
)

func main() {
	r := csv.NewReader(os.Stdin)
	var v []int
	idx := 0

	for {
		record, err := r.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			log.Fatalf( "error reading input:", err)
		}

		for _, token := range record {
			n, err := strconv.Atoi(token)
			if err != nil {
				log.Fatalf("error parsing integer:", err)
			}
			v = append(v, n)
		}
	}

	v[1] = 12;
	v[2] = 2;
	cmd := v[0:4]

	for cmd[0] != 99 {
		var r int
		switch cmd[0] {
		case 1: r = v[cmd[1]] + v[cmd[2]]
		case 2: r = v[cmd[1]] * v[cmd[2]]
		default:
			log.Fatal("Bad opcode")
		}
		if( cmd[3] < 0 || cmd[3] > 127 ) {
			log.Fatal("Bad index")
		}
		v[cmd[3]] = r;
		idx += 4
		cmd = v[idx:idx+4]
	}
	fmt.Printf("%d\n", v[0]);
}
