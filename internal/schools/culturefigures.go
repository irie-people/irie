package schools

import "github.com/irie-people/irie/internal/brand"

// The figures for American Pie's American culture
// (docs/proposals/american-pie.md): how people spent a day in 2025, what
// Americans spent on recreation in 2025, who went to the arts in 2022,
// and the languages spoken at home in 2025. The tests hold them to their
// sources' printed totals and to each other.

// cultureActivity is a kind of activity in the American Time Use Survey,
// in hours a day, averaged over every day of the year and every person 15
// and over; Parts are its own activities, where the survey divides it.
type cultureActivity struct {
	Name  string
	Hours float64
	About string
	Parts []cultureActivity
}

// cultureDayHours is Table 1's printed total, which its activities add up
// to, give or take their rounding.
const cultureDayHours = 24.00

// cultureDay2025 is Table 1's activities, with personal care's sleep from
// the same table and leisure's activities from Table 11A.
var cultureDay2025 = []cultureActivity{
	{Name: "Personal care", Hours: 9.80, About: "\"Personal care activities include sleeping, grooming (such as bathing or dressing), health-related self-care, and personal or private activities.\"",
		Parts: []cultureActivity{
			{Name: "Sleeping", Hours: 9.03, About: "\"Includes naps and spells of sleeplessness.\""},
			{Name: "Other personal care", Hours: 0.77, About: "Grooming, health-related self-care, and personal or private activities: our subtraction, personal care less sleeping."},
		}},
	{Name: "Leisure and sports", Hours: 5.16, About: "\"The leisure and sports category includes time spent in sports, exercise, and recreation; socializing and communicating; and other leisure activities.\" Watching TV took half of it.",
		Parts: []cultureActivity{
			{Name: "Watching TV", Hours: 2.61},
			{Name: "Playing games and computer use for leisure", Hours: 0.62, About: "\"This includes time spent playing board games, video games, using social media, and other computer activities done for leisure.\""},
			{Name: "Socializing and communicating", Hours: 0.58},
			{Name: "Other leisure and sports, with travel", Hours: 0.38, About: "Other leisure and sports activities, including the travel for them."},
			{Name: "Relaxing and thinking", Hours: 0.35},
			{Name: "Sports, exercise and recreation", Hours: 0.34, About: "Participating in sports, exercise and recreation."},
			{Name: "Reading", Hours: 0.27, About: "Reading for personal interest."},
		}},
	{Name: "Working", Hours: 3.32, About: "Working and work-related activities, averaged over every day and every person, working or not: on the days they worked, full-time employed people worked 8.1 hours."},
	{Name: "Household activities", Hours: 1.99, About: "\"Household activities are activities done by individuals to maintain their households\": housework, cooking, lawn and garden care, pet care, the upkeep of vehicles and homes, and household management."},
	{Name: "Eating and drinking", Hours: 1.21},
	{Name: "Purchasing goods and services", Hours: 0.69},
	{Name: "Caring for household members", Hours: 0.49, About: "Caring for and helping household members, most of it children."},
	{Name: "Educational activities", Hours: 0.44, About: "Attending class, and homework and research, most of it."},
	{Name: "Organizational, civic and religious activities", Hours: 0.28, About: "Religious and spiritual activities, and volunteering, most of it."},
	{Name: "Other activities", Hours: 0.27, About: "Activities not elsewhere classified."},
	{Name: "Telephone calls, mail and e-mail", Hours: 0.19},
	{Name: "Caring for others", Hours: 0.15, About: "Caring for and helping people outside the household."},
}

// cultureRecreationLine is a line of the national accounts' Table 2.5.5,
// recreation's spending by function, in millions of dollars.
type cultureRecreationLine struct {
	Name     string
	Line     int
	Millions float64
	About    string
	Parts    []cultureRecreationLine
}

// cultureRecreationTotal is line 73, recreation, and cultureAllSpending
// line 1, all personal consumption expenditures, both 2025's.
const (
	cultureRecreationTotal = 1956424.0
	cultureAllSpending     = 20870150.0
)

// cultureRecreation2025 is recreation's lines in 2025.
var cultureRecreation2025 = []cultureRecreationLine{
	{Name: "Video, audio and computers", Line: 74, Millions: 580683, About: "Video and audio equipment, computers, and related services.",
		Parts: []cultureRecreationLine{
			{Name: "Information processing equipment", Line: 76, Millions: 326628},
			{Name: "Services for video, audio and computers", Line: 77, Millions: 161461, About: "Services related to video and audio goods and computers."},
			{Name: "Video and audio equipment", Line: 75, Millions: 92593},
		}},
	{Name: "Sports and recreational goods", Line: 78, Millions: 459000, About: "Sports and recreational goods and related services.",
		Parts: []cultureRecreationLine{
			{Name: "Other sporting and recreational goods", Line: 80, Millions: 350735},
			{Name: "Sports and recreational vehicles", Line: 79, Millions: 99972},
			{Name: "Maintenance and repair", Line: 81, Millions: 8293, About: "Maintenance and repair of recreational vehicles and sports equipment."},
		}},
	{Name: "Clubs, parks, theaters and museums", Line: 82, Millions: 306469, About: "Membership clubs, sports centers, parks, theaters, and museums.",
		Parts: []cultureRecreationLine{
			{Name: "Admissions", Line: 85, Millions: 112458, About: "Admissions to specified spectator amusements.",
				Parts: []cultureRecreationLine{
					{Name: "Live entertainment, not sports", Line: 87, Millions: 57289, About: "Live entertainment, excluding sports."},
					{Name: "Spectator sports", Line: 88, Millions: 43512},
					{Name: "Motion picture theaters", Line: 86, Millions: 11656},
				}},
			{Name: "Amusement parks and campgrounds", Line: 84, Millions: 91606, About: "Amusement parks, campgrounds, and related recreational services."},
			{Name: "Membership clubs and sports centers", Line: 83, Millions: 84610, About: "Membership clubs and participant sports centers."},
			{Name: "Museums and libraries", Line: 89, Millions: 17796},
		}},
	{Name: "Gambling", Line: 91, Millions: 214027},
	{Name: "Pets", Line: 92, Millions: 192287, About: "Pets, pet products, and related services."},
	{Name: "Magazines, newspapers and books", Line: 90, Millions: 159042, About: "Magazines, newspapers, books, and stationery."},
	{Name: "Package tours", Line: 94, Millions: 25247},
	{Name: "Photographic goods and services", Line: 93, Millions: 19670},
}

// cultureArts2022 is the 2022 Survey of Public Participation in the
// Arts: the share of adults who attended at least one arts event in
// person in the 12 months to July 2022, and in the surveys before.
var cultureArts2022 = struct {
	Attended, Attended2017, Attended2012 float64
}{47.9, 53.8, 50.2}

// cultureArtsWays are Figure 1's ways adults took part in the arts in
// 2022, in percent and millions of adults: one adult can be in several.
var cultureArtsWays = []struct {
	Name     string
	Percent  int
	Millions int
}{
	{"Consumed art via media", 75, 184},
	{"Read books and/or literature", 53, 131},
	{"Personally created and/or performed art", 52, 129},
	{"Attended arts events in person", 48, 122},
	{"Learned an art form or subject", 29, 71},
}

// cultureArtsEvents are Figure 3's events, in percent of adults who went
// to each in 2022; Arts says it counts in the attendance of arts events.
var cultureArtsEvents = []struct {
	Name    string
	Percent float64
	Arts    bool
}{
	{"Movies", 43.1, false},
	{"Park, building, monument, neighborhood visited for historic or design purposes", 26.0, true},
	{"Other performing arts", 21.2, true},
	{"Outdoor performing arts festival", 18.7, true},
	{"Art museum or gallery", 17.7, true},
	{"Crafts fair or a visual arts festival", 17.1, true},
	{"Musical stage play", 10.3, true},
	{"Jazz music", 6.3, true},
	{"Classical music performance", 4.6, true},
	{"Non-musical stage play", 4.5, true},
	{"Latin, Spanish, or salsa music", 3.9, true},
	{"Other dance", 3.3, true},
	{"Ballet", 2.0, true},
	{"Film festivals", 1.4, false},
	{"Opera", 0.7, true},
}

// cultureLanguage is one of the Census Bureau's forty-two groups of
// languages spoken at home, with the people 5 and over who speak it, the
// four-group class it is in, Table C16001's line it is part of, and the
// Census Bureau's examples of it.
type cultureLanguage struct {
	Name     string
	People   int
	Group    string
	C16001   string
	Examples string
}

// The four groups, in the Census Bureau's order.
var cultureLanguageGroups = []string{"Spanish", "Other Indo-European languages", "Asian and Pacific Island languages", "All other languages"}

// culturePeople5 is Table C16001's total, people 5 and over, and
// cultureOnlyEnglish those who speak only English at home.
const (
	culturePeople5     = 323581343
	cultureOnlyEnglish = 249390588
)

// cultureC16001 are Table C16001's languages: the people who speak each,
// and those of them who speak English "very well" and less than "very
// well", as the table prints them.
var cultureC16001 = []struct {
	Name                 string
	People, Well, NotWel int
}{
	{"Spanish", 44921985, 27639375, 17282610},
	{"French, Haitian, or Cajun", 2159600, 1462418, 697182},
	{"German or other West Germanic languages", 1441853, 1117499, 324354},
	{"Russian, Polish, or other Slavic languages", 2226195, 1411117, 815078},
	{"Other Indo-European languages", 7035332, 4979382, 2055950},
	{"Korean", 1173323, 601675, 571648},
	{"Chinese (incl. Mandarin, Cantonese)", 3775645, 1953218, 1822427},
	{"Vietnamese", 1659708, 736374, 923334},
	{"Tagalog (incl. Filipino)", 1969835, 1411475, 558360},
	{"Other Asian and Pacific Island languages", 3710330, 2540182, 1170148},
	{"Arabic", 1366367, 931704, 434663},
	{"Other and unspecified languages", 2750582, 2034064, 716518},
}

// cultureLanguages are Table B16001's forty-two, with Appendix A's
// examples where they say more than the name.
var cultureLanguages = []cultureLanguage{
	{"Spanish", 44921985, "Spanish", "Spanish", "Spanish, Ladino"},
	{"French (incl. Cajun)", 1222687, "Other Indo-European languages", "French, Haitian, or Cajun", "French, Cajun"},
	{"Haitian", 936913, "Other Indo-European languages", "French, Haitian, or Cajun", ""},
	{"Italian", 484589, "Other Indo-European languages", "Other Indo-European languages", ""},
	{"Portuguese", 1037525, "Other Indo-European languages", "Other Indo-European languages", "Portuguese, Kabuverdianu"},
	{"German", 833996, "Other Indo-European languages", "German or other West Germanic languages", "German, Luxembourgian"},
	{"Yiddish, Pennsylvania Dutch or other West Germanic languages", 607857, "Other Indo-European languages", "German or other West Germanic languages", "Yiddish, Dutch"},
	{"Greek", 241722, "Other Indo-European languages", "Other Indo-European languages", ""},
	{"Russian", 1001388, "Other Indo-European languages", "Russian, Polish, or other Slavic languages", ""},
	{"Polish", 483852, "Other Indo-European languages", "Russian, Polish, or other Slavic languages", ""},
	{"Serbo-Croatian", 231322, "Other Indo-European languages", "Russian, Polish, or other Slavic languages", "Serbo-Croatian, Croatian, Serbian"},
	{"Ukrainian or other Slavic languages", 509633, "Other Indo-European languages", "Russian, Polish, or other Slavic languages", "Czech, Slovak, Ukrainian"},
	{"Armenian", 257424, "Other Indo-European languages", "Other Indo-European languages", ""},
	{"Persian (incl. Farsi, Dari)", 621079, "Other Indo-European languages", "Other Indo-European languages", "Iranian Persian (Farsi), Dari"},
	{"Gujarati", 562428, "Other Indo-European languages", "Other Indo-European languages", ""},
	{"Hindi", 1023916, "Other Indo-European languages", "Other Indo-European languages", ""},
	{"Urdu", 624592, "Other Indo-European languages", "Other Indo-European languages", ""},
	{"Punjabi", 381611, "Other Indo-European languages", "Other Indo-European languages", ""},
	{"Bengali", 494741, "Other Indo-European languages", "Other Indo-European languages", ""},
	{"Nepali, Marathi, or other Indic languages", 590410, "Other Indo-European languages", "Other Indo-European languages", "Nepali, Marathi, Konkani"},
	{"Other Indo-European languages", 715295, "Other Indo-European languages", "Other Indo-European languages", "Albanian, Lithuanian, Pashto, Romanian, Swedish"},
	{"Telugu", 650020, "Asian and Pacific Island languages", "Other Asian and Pacific Island languages", ""},
	{"Tamil", 401880, "Asian and Pacific Island languages", "Other Asian and Pacific Island languages", ""},
	{"Malayalam, Kannada, or other Dravidian languages", 338774, "Asian and Pacific Island languages", "Other Asian and Pacific Island languages", "Malayalam, Kannada"},
	{"Chinese (incl. Mandarin, Cantonese)", 3775645, "Asian and Pacific Island languages", "Chinese (incl. Mandarin, Cantonese)", "Mandarin Chinese, Min Nan Chinese (incl. Taiwanese), Yue Chinese (Cantonese)"},
	{"Japanese", 486675, "Asian and Pacific Island languages", "Other Asian and Pacific Island languages", ""},
	{"Korean", 1173323, "Asian and Pacific Island languages", "Korean", ""},
	{"Hmong", 239027, "Asian and Pacific Island languages", "Other Asian and Pacific Island languages", ""},
	{"Vietnamese", 1659708, "Asian and Pacific Island languages", "Vietnamese", ""},
	{"Khmer", 206165, "Asian and Pacific Island languages", "Other Asian and Pacific Island languages", "Central Khmer (Cambodian)"},
	{"Thai, Lao, or other Tai-Kadai languages", 314018, "Asian and Pacific Island languages", "Other Asian and Pacific Island languages", "Thai, Lao"},
	{"Other languages of Asia", 534963, "Asian and Pacific Island languages", "Other Asian and Pacific Island languages", "Burmese, Tibetan, Turkish"},
	{"Tagalog (incl. Filipino)", 1969835, "Asian and Pacific Island languages", "Tagalog (incl. Filipino)", "Tagalog, Filipino"},
	{"Ilocano, Samoan, Hawaiian, or other Austronesian languages", 538808, "Asian and Pacific Island languages", "Other Asian and Pacific Island languages", "Hawaiian, Cebuano (Bisayan), Iloko (Ilocano), Indonesian, Samoan"},
	{"Navajo", 139312, "All other languages", "Other and unspecified languages", ""},
	{"Other Native languages of North America", 160585, "All other languages", "Other and unspecified languages", "Apache languages, Cherokee, Dakota languages, Tohono O'odham"},
	{"Arabic", 1366367, "All other languages", "Arabic", ""},
	{"Hebrew", 247683, "All other languages", "Other and unspecified languages", ""},
	{"Amharic, Somali, or other Afro-Asiatic languages", 705688, "All other languages", "Other and unspecified languages", "Amharic, Chaldean Neo-Aramaic, Somali, Tigrinya"},
	{"Yoruba, Twi, Igbo, or other languages of Western Africa", 731932, "All other languages", "Other and unspecified languages", "Akan (incl. Fanti, Twi), Igbo (Ibo), Wolof, Yoruba"},
	{"Swahili or other languages of Central, Eastern, and Southern Africa", 401107, "All other languages", "Other and unspecified languages", "Bantu languages, Lingala, Swahili"},
	{"Other and unspecified languages", 364275, "All other languages", "Other and unspecified languages", "Hungarian, Jamaican Creole English, Unspecified"},
}

// cultureSources are the slice's sources, each read on 2 December 2026.
var cultureSources = []Source{
	{ID: "culture-bls-atus-2025", Title: "American Time Use Survey — 2025 Results, news release USDL-26-1022, 25 June 2026", By: "Bureau of Labor Statistics, U.S. Department of Labor", URL: "https://www.bls.gov/news.release/pdf/atus.pdf", Read: "2026-12-02"},
	{ID: "culture-bea-pce-function", Title: "National Income and Product Accounts, Table 2.5.5, Personal Consumption Expenditures by Function, 2025 (BEA's NIPA data files)", By: "Bureau of Economic Analysis, U.S. Department of Commerce", URL: "https://apps.bea.gov/national/Release/TXT/NipaDataA.txt", Read: "2026-12-02"},
	{ID: "culture-nea-sppa-2022", Title: "Arts Participation Patterns in 2022: Highlights from the Survey of Public Participation in the Arts, October 2023", By: "National Endowment for the Arts, Office of Research & Analysis", URL: "https://www.arts.gov/sites/default/files/2022-SPPA-final.pdf", Read: "2026-12-02"},
	{ID: "culture-acs-c16001", Title: "American Community Survey, 2025 1-year estimates, Table C16001, Language Spoken at Home for the Population 5 Years and Over (table-based summary file)", By: "U.S. Census Bureau", URL: "https://www2.census.gov/programs-surveys/acs/summary_file/2025/table-based-SF/data/1YRData/acsdt1y2025-c16001.dat", Read: "2026-12-02"},
	{ID: "culture-acs-b16001", Title: "American Community Survey, 2025 1-year estimates, Table B16001, Language Spoken at Home by Ability to Speak English for the Population 5 Years and Over (table-based summary file)", By: "U.S. Census Bureau", URL: "https://www2.census.gov/programs-surveys/acs/summary_file/2025/table-based-SF/data/1YRData/acsdt1y2025-b16001.dat", Read: "2026-12-02"},
	{ID: "culture-acs-definitions", Title: "American Community Survey and Puerto Rico Community Survey 2025 Subject Definitions: Language Spoken at Home, and Appendix A's Four and Forty-Two Group Classifications of Languages", By: "U.S. Census Bureau", URL: "https://www2.census.gov/programs-surveys/acs/tech_docs/subject_definitions/2025_ACSSubjectDefinitions.pdf", Read: "2026-12-02"},
	{ID: "culture-markets-media", Title: "Markets: Media & creators, the companies of streaming, TV, film, music and creators", By: brand.Name + " People", URL: "https://irie-people.github.io/markets/#market=video-streaming-us", Read: "2026-12-02"},
}
