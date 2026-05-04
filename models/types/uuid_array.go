package types

import (
	"database/sql/driver"
	"errors"
	"fmt"
	"strings"

	"github.com/google/uuid"
)

/**
* UUIDArray adalah tipe data custom yang merepresentasikan array dari UUID.
* Ini dapat digunakan untuk menyimpan beberapa UUID dalam satu field,
* misalnya seperti dalam kasus di mana Anda ingin menyimpan daftar UUID yang
* terkait dengan suatu entitas.
 */
type UUIDArray []uuid.UUID

// Scan adalah metode yang mengimplementasikan interface sql.Scanner untuk UUIDArray.
// Metode ini digunakan untuk mengkonversi nilai dari database ke UUIDArray.
func (a *UUIDArray) Scan(value interface{}) error {
	// {213213sadadsa,adawdsadsa,1231231} nilai value

	var str string // variabel penampung string yang akan di-scan

	// cek tipe data value yang diterima
	switch v := value.(type) {
	case []byte:
		// jika value adalah []byte, konversi ke string
		str = string(v)
	case string:
		// jika value sudah berupa string, langsung gunakan
		str = v
	default:
		// jika tipe data tidak didukung, kembalikan error
		return errors.New("failed to parse UUIDArray: unsupport data type")
	}

	// hapus kurung kurawal di awal dan akhir string
	str = strings.TrimPrefix(str, "{")
	str = strings.TrimSuffix(str, "}")

	// split string berdasarkan koma untuk mendapatkan setiap UUID
	parts := strings.Split(str, ",")

	// konversi setiap UUID ke UUIDArray
	// make(datatype, length, capacity)
	*a = make(UUIDArray, 0, len(parts))
	for _, s := range parts {
		// hapus spasi dan tanda kutip di sekitar UUID
		s = strings.TrimSpace(strings.Trim(s, `"`))
		if s == "" {
			continue // lewati jika string kosong
		}
		uuid, err := uuid.Parse(s)
		if err != nil {
			// kembalikan error jika parsing gagal
			return fmt.Errorf("invalid UUID in Array: %v", err)
		}
		// tambahkan UUID yang valid ke UUIDArray
		*a = append(*a, uuid)
	}

	return nil
}

// Metode Value untuk merubah value UUIDArray menjadi format yang dapat disimpan di database (POSTGRESQL).
// receiver a tidak menggunakan pointer karena kita hanya perlu mengembalikan nilai, bukan memodifikasi UUIDArray itu sendiri.
func (a UUIDArray) Value() (driver.Value, error) {
	// ekspektasi nilai uuid array dalam format PostgreSQL: {"uuid1","uuid2","uuid3"}
	// {"213213sadadsa","adawdsadsa","1231231"}

	if len(a) == 0 {
		// kembalikan array kosong jika tidak ada UUID
		return "{}", nil
	}

	// buat variabel untuk menyimpan format string yang akan dikembalikan
	postgreFormat := make([]string, 0, len(a))

	// konversi setiap UUID ke string dan tambahkan ke postgreFormat
	for _, value := range a {
		postgreFormat = append(postgreFormat, fmt.Sprintf(`"%s"`, value.String()))
		// sama dengan postgreFormat = append(postgreFormat, `"` + value.String() + `"`)
	}

	// gabungkan semua UUID dalam format yang diharapkan oleh PostgreSQL
	return "{" + strings.Join(postgreFormat, ",") + "}", nil
}

// GormDataType agar GORM dapat mengenali bahwa tipe data ini di database dikenali sebagai apa.
func (UUIDArray) GormDataType() string {
	// GORMDataType digunakan untuk memberitahu GORM bahwa tipe data ini adalah array UUID.
	return "uuid[]"
}
