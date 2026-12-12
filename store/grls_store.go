package store

import (
	"context"
)

type Model struct {
	Id               int    `db:"id"`
	Is_excluded      bool   `db:"is_excluded"`
	Sobriquet        string `db:"sobriquet"`
	Principal_name   string `db:"principal_name"`
	Hotness_quotient int    `db:"hotness_quotient"`
	Nationality      string `db:"nationality"`
	Ranking          string `db:"ranking"`
	Flags            string `db:"flags"`
	TH_url           string `db:"TH_url"`
	Movie_count      int    `db:"movie_count"`
}

type ModelExtended struct {
	Id               int    `db:"id"`
	Is_excluded      bool   `db:"is_excluded"`
	Sobriquet        string `db:"sobriquet"`
	Principal_name   string `db:"principal_name"`
	Aliases          string `db:"aliases"`
	Hotness_quotient int    `db:"hotness_quotient"`
	Ranking          string `db:"ranking"`
	Year_of_birth    string `db:"year_of_birth"`
	Nationality      string `db:"nationality"`
	Flags            string `db:"flags"`
	Comment          string `db:"comment"`
	Movie_count      int    `db:"movie_count"`
	TH_url           string `db:"TH_url"`
	RF_url           string `db:"RF_url"`
	FA_url           string `db:"FA_url"`
	BR_url           string `db:"BR_url"`
	PF_url           string `db:"PF_url"`
	PR_url           string `db:"PR_url"`
	AR_url           string `db:"AR_url"`
	ASHP             string `db:"ASHP"`
	ASIZ             string `db:"ASIZ"`
	ATTR             string `db:"ATTR"`
	BILD             string `db:"BILD"`
	BRDR             string `db:"BRDR"`
	BRSH             string `db:"BRSH"`
	BSIZ             string `db:"BSIZ"`
	CMPX             string `db:"CMPX"`
	ETHN             string `db:"ETHN"`
	EYES             string `db:"EYES"`
	HAIR             string `db:"HAIR"`
	MONS             string `db:"MONS"`
	NPCL             string `db:"NPCL"`
	NPPF             string `db:"NPPF"`
	NPSH             string `db:"NPSH"`
	NPSZ             string `db:"NPSZ"`
	PUAT             string `db:"PUAT"`
	YTHF             string `db:"YTHF"`
}

type ModelAssociate struct {
	Id             int    `db:"id"`
	Sobriquet      string `db:"sobriquet"`
	Principal_name string `db:"principal_name"`
}

type Movie struct {
	Id           int    `db:"id"`
	Title        string `db:"title"`
	Comment      string `db:"comment"`
	Rating       string `db:"rating"`
	Participants int    `db:"participants"`
	Flags        string `db:"flags"`
	Names        string `db:"names"`
	Image_folder string `db:"image_folder"`
}

type AttrDesc struct {
	Abbrev  string `db:"abbrev"`
	L2_desc string `db:"l2_desc"`
}

type Flag struct {
	Flag_abbrev string `db:"flag_abbrev"`
}

type ContactSheet struct {
	Image_name string `db:"image_name"`
	Model_id   int    `db:"model_id"`
}

type Interface interface {
	GetModelList(ctx context.Context, term string) ([]Model, error)
	GetModel(ctx context.Context, id int) (ModelExtended, error)
	GetModelAssociateList(ctx context.Context, id int) ([]ModelAssociate, error)
	GetMovieList(ctx context.Context, model_id int) ([]Movie, error)
	GetAttrDescList(ctx context.Context, attr_abbrev string) ([]AttrDesc, error)
	GetFlagList(ctx context.Context, flag_type string) ([]Flag, error)
	GetContactSheet(ctx context.Context, image_list string) ([]ContactSheet, error)
	CreateModel(ctx context.Context, jsonString string) error
}

// type Interface interface {
// 	GetModelList(ctx context.Context) ([]Model, error)
// 	GetByID(ctx context.Context, id uuid.UUID) (Movie, error)
// 	Create(ctx context.Context, jsonString string) error
// 	Update(ctx context.Context, jsonString string) error
// 	Delete(ctx context.Context, jsonString string) error
// }
