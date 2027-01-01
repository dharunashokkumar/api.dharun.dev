package api

// What people call a commodity, and what Agmarknet calls it. Agmarknet's names are its
// own ("Bhindi(Ladies Finger)", "Raddish", "Cucumbar(Kheera)"), so a request may use the
// everyday English, Hindi (or Marathi) and Tamil words below, in any of the scripts.

import (
	"sort"
	"strings"
	"unicode"

	"golang.org/x/text/unicode/norm"
)

// mandiAliases is written by hand; only words that mean one commodity are in it. Plain
// "dhaniya" (leaves or seed), "methi" (leaves or seed) and "poosanikai" (pumpkin or ash
// gourd) are left out for that reason. The first of names that the data holds is the one
// a word finds: Agmarknet has renamed some commodities, and both names stay listed.
var mandiAliases = []struct {
	names []string
	words string // separated by ";"
}{
	{[]string{"Tomato"}, "tamatar; tamaatar; thakkali; takkali; टमाटर; टोमॅटो; தக்காளி"},
	{[]string{"Onion"}, "pyaz; pyaaz; piyaz; kanda; vengayam; venkayam; प्याज; प्याज़; कांदा; வெங்காயம்"},
	{[]string{"Potato"}, "aloo; alu; aaloo; batata; urulaikizhangu; urulaikilangu; आलू; बटाटा; உருளைக்கிழங்கு"},
	{[]string{"Bhindi(Ladies Finger)", "Ladies Finger"}, "bhindi; bhendi; okra; lady finger; lady's finger; vendakkai; vendaikkai; भिंडी; भिन्डी; भेंडी; வெண்டைக்காய்"},
	{[]string{"Brinjal"}, "baingan; baigan; eggplant; aubergine; vangi; kathirikai; kathirikkai; katharikkai; kathrikai; बैंगन; बैगन; वांगी; கத்தரிக்காய்; கத்திரிக்காய்"},
	{[]string{"Cabbage"}, "patta gobhi; patta gobi; band gobhi; muttaikose; muttaikos; पत्ता गोभी; बंद गोभी; கோஸ்; முட்டைக்கோஸ்"},
	{[]string{"Cauliflower"}, "phool gobhi; phool gobi; phul gobi; gobhi; gobi; फूल गोभी; फूलगोभी; गोभी; காலிஃபிளவர்; காலிபிளவர்; பூக்கோசு"},
	{[]string{"Carrot"}, "gajar; गाजर; கேரட்"},
	{[]string{"Beetroot"}, "chukandar; चुकंदर; பீட்ரூட்"},
	{[]string{"Raddish"}, "radish; mooli; muli; mullangi; मूली; मुळा; முள்ளங்கி"},
	{[]string{"Green Chilli"}, "green chili; green chilies; green chillies; hari mirch; hari mirchi; pachai milagai; हरी मिर्च; हिरवी मिरची; பச்சை மிளகாய்"},
	{[]string{"Dry Chillies", "Chili Red"}, "dry chilli; dry chili; red chilli; red chili; red chillies; lal mirch; lal mirchi; sukhi mirch; लाल मिर्च; सूखी मिर्च; காய்ந்த மிளகாய்; வர மிளகாய்; சிவப்பு மிளகாய்"},
	{[]string{"Garlic"}, "lahsun; lehsun; lasun; lahsan; poondu; लहसुन; लसूण; பூண்டு"},
	{[]string{"Ginger(Green)"}, "ginger; green ginger; fresh ginger; adrak; inji; अदरक; आले; இஞ்சி"},
	{[]string{"Ginger(Dry)"}, "dry ginger; sonth; saunth; sukku; सोंठ; சுக்கு"},
	{[]string{"Coriander(Leaves)"}, "coriander leaves; cilantro; hara dhaniya; hara dhania; dhaniya patta; kothamalli; kothimbir; kothmir; हरा धनिया; धनिया पत्ता; कोथिंबीर; கொத்தமல்லி"},
	{[]string{"Corriander seed"}, "coriander seed; dhaniya seed; sabut dhaniya; साबुत धनिया"},
	{[]string{"Bottle gourd"}, "lauki; ghiya; doodhi; dudhi; sorakkai; suraikkai; surakkai; लौकी; घिया; दूधी; சுரைக்காய்"},
	{[]string{"Bitter gourd"}, "karela; pavakkai; paavakkai; pagarkai; करेला; कारले; பாகற்காய்"},
	{[]string{"Ridgeguard(Tori)"}, "ridge gourd; ridgegourd; tori; torai; turai; peerkangai; peerkankai; तोरी; तोरई; तुरई; பீர்க்கங்காய்"},
	{[]string{"Snakeguard"}, "snake gourd; snakegourd; chichinda; pudalangai; चिचिंडा; புடலங்காய்"},
	{[]string{"Ashgourd"}, "ash gourd; white pumpkin; petha; पेठा; வெண்பூசணி; நீர்ப்பூசணி"},
	{[]string{"Pumpkin"}, "kaddu; parangikai; parangikkai; कद्दू; भोपळा; பரங்கிக்காய்"},
	{[]string{"Cucumbar(Kheera)"}, "cucumber; kheera; khira; vellarikai; vellarikkai; खीरा; வெள்ளரிக்காய்"},
	{[]string{"Drumstick"}, "sahjan; shevga; murungakkai; murungakai; murungaikkai; सहजन; शेवगा; முருங்கைக்காய்"},
	{[]string{"Capsicum"}, "shimla mirch; bell pepper; kudai milagai; kudamilagai; शिमला मिर्च; ढोबळी मिरची; குடைமிளகாய்"},
	{[]string{"Beans"}, "बीन्स; பீன்ஸ்"},
	{[]string{"French Beans(Frasbean)"}, "french beans; french bean; farasbi; फरसबी"},
	{[]string{"Cluster beans"}, "gawar; gavar; guar phali; gwar phali; kothavarangai; ग्वार फली; गवार; கொத்தவரங்காய்"},
	{[]string{"Green Peas", "Peas Wet"}, "peas; matar; mutter; pattani; मटर; वाटाणा; பட்டாணி; பச்சைப் பட்டாணி"},
	{[]string{"Spinach"}, "palak; पालक"},
	{[]string{"Methi(Leaves)"}, "methi leaves; methi patta; fenugreek leaves; मेथी पत्ता; வெந்தயக்கீரை"},
	{[]string{"Methi Seeds"}, "methi seed; methi dana; fenugreek seed; vendhayam; venthayam; मेथी दाना; வெந்தயம்"},
	{[]string{"Mint(Pudina)"}, "mint; pudina; puthina; mint leaves; पुदीना; புதினா"},
	{[]string{"Banana"}, "kela; vazhaipazham; vazhapazham; केला; केळी; வாழைப்பழம்"},
	{[]string{"Banana - Green"}, "raw banana; green banana; kachcha kela; kacha kela; vazhakkai; vazhaikkai; कच्चा केला; வாழைக்காய்"},
	{[]string{"Mango(Raw-Ripe)", "Mango"}, "aam; mambazham; maambazham; आम; आंबा; மாம்பழம்"},
	{[]string{"Apple"}, "seb; सेब; सफरचंद; ஆப்பிள்"},
	{[]string{"Papaya"}, "papita; pappali; पपीता; पपई; பப்பாளி"},
	{[]string{"Guava"}, "amrud; amrood; koyya; koyyapazham; अमरूद; पेरू; கொய்யா; கொய்யாப்பழம்"},
	{[]string{"Pomegranate"}, "anar; madhulai; mathulai; अनार; डाळिंब; மாதுளை"},
	{[]string{"Grapes"}, "angoor; angur; dratchai; अंगूर; द्राक्षे; திராட்சை"},
	{[]string{"Orange"}, "santra; narangi; संतरा; संत्रा; ஆரஞ்சு"},
	{[]string{"Mousambi(Sweet Lime)"}, "mosambi; mausambi; sweet lime; sathukudi; मोसंबी; मौसंबी; சாத்துக்குடி"},
	{[]string{"Lemon"}, "nimbu; elumichai; नींबू; निंबू; எலுமிச்சை"},
	{[]string{"Pineapple"}, "ananas; annasi; अनानास; अननस; அன்னாசி"},
	{[]string{"Water Melon"}, "tarbuj; tarbooj; tarbooz; kalingad; tharpoosani; तरबूज; कलिंगड; தர்பூசணி"},
	{[]string{"Coconut"}, "nariyal; thengai; नारियल; नारळ; தேங்காய்"},
	{[]string{"Tender Coconut"}, "ilaneer; elaneer; शहाळे; இளநீர்"},
	{[]string{"Chikoos(Sapota)"}, "sapota; chikoo; chiku; चीकू; சப்போட்டா"},
	{[]string{"Jack Fruit(Ripe)"}, "jackfruit; kathal; phanas; palapazham; कटहल; फणस; பலாப்பழம்"},
	{[]string{"Amla(Nelli Kai)"}, "amla; gooseberry; nellikai; nellikkai; आंवला; आवळा; நெல்லிக்காய்"},
	{[]string{"Wheat"}, "gehu; gehun; gahu; godhumai; gothumai; गेहूं; गेहूँ; गहू; கோதுமை"},
	{[]string{"Paddy(Common)", "Paddy(Dhan)(Common)"}, "paddy; dhan; dhaan; nel; nellu; paddy(dhan)(common); paddy(common); paddy(dhan); धान; நெல்"},
	{[]string{"Paddy(Basmati)", "Paddy(Dhan)(Basmati)"}, "basmati paddy; paddy(dhan)(basmati); paddy(basmati); basmati dhan"},
	{[]string{"Rice"}, "chawal; arisi; tandul; चावल; तांदूळ; அரிசி"},
	{[]string{"Maize"}, "makka; makkah; makai; corn; makkacholam; मक्का; मका; மக்காச்சோளம்"},
	{[]string{"Jowar(Sorghum)"}, "jowar; jwar; jwari; sorghum; ज्वार; ज्वारी; சோளம்"},
	{[]string{"Bajra(Pearl Millet/Cumbu)"}, "bajra; bajri; pearl millet; cumbu; kambu; बाजरा; बाजरी; கம்பு"},
	{[]string{"Ragi(Finger Millet)"}, "ragi; finger millet; nachni; kezhvaragu; kelvaragu; रागी; नाचणी; கேழ்வரகு; ராகி"},
	{[]string{"Barley(Jau)"}, "barley; jau; जौ; பார்லி"},
	{[]string{"Bengal Gram(Gram)(Whole)"}, "bengal gram; gram; chana; channa; harbhara; kondakadalai; kondaikadalai; चना; हरभरा; கொண்டைக்கடலை"},
	{[]string{"Bengal Gram Dal(Chana Dal)"}, "chana dal; channa dal; kadalai paruppu; चना दाल; கடலைப்பருப்பு"},
	{[]string{"Kabuli Chana(Chickpeas-White)"}, "kabuli chana; white chickpeas; काबुली चना"},
	{[]string{"Red gram/Arhar/Tur(whole)", "Arhar(Tur/Red Gram)(Whole)"}, "arhar; tur; toor; tuar; red gram; pigeon pea; arhar (tur/red gram)(whole); thuvarai; अरहर; तूर; துவரை"},
	{[]string{"Red gram split/Arhar dal/Tur dal", "Arhar Dal(Tur Dal)"}, "toor dal; tur dal; arhar dal; arhar dal(tur dal); thuvaram paruppu; अरहर दाल; तूर दाल; तुअर दाल; துவரம் பருப்பு"},
	{[]string{"Green Gram(Moong)(Whole)", "Green Gram (Moong)(Whole)"}, "moong; mung; green gram; pachai payaru; मूंग; मूँग; मूग; பச்சைப்பயறு; பாசிப்பயறு"},
	{[]string{"Green Gram Dal(Moong Dal)"}, "moong dal; mung dal; pasi paruppu; मूंग दाल; मूँग दाल; பாசிப்பருப்பு"},
	{[]string{"Black Gram(Urd Beans)(Whole)", "Black Gram (Urd Beans)(Whole)"}, "urad; urd; udid; black gram; ulundu; ulunthu; उड़द; उडीद; உளுந்து"},
	{[]string{"Black Gram Dal(Urd Dal)"}, "urad dal; urd dal; ulutham paruppu; उड़द दाल; உளுத்தம் பருப்பு"},
	{[]string{"Lentil(Masur)(Whole)"}, "lentil; masur; masoor; मसूर"},
	{[]string{"Masur Dal"}, "masoor dal; मसूर दाल; மைசூர் பருப்பு"},
	{[]string{"Soyabean"}, "soybean; soya bean; soya; सोयाबीन; சோயாபீன்ஸ்"},
	{[]string{"Mustard"}, "sarson; sarso; mohri; kadugu; सरसों; मोहरी; கடுகு"},
	{[]string{"Groundnut"}, "peanut; ground nut; moongphali; mungfali; mungphali; nilakadalai; verkadalai; मूंगफली; मूँगफली; நிலக்கடலை; வேர்க்கடலை"},
	{[]string{"Sesamum(Sesame,Gingelly,Til)"}, "sesame; sesamum; gingelly; til; ellu; तिल; तीळ; எள்"},
	{[]string{"Sunflower/Sunflower Seed", "Sunflower"}, "sunflower; sunflower seed; surajmukhi; सूरजमुखी; சூரியகாந்தி"},
	{[]string{"Castor Seed"}, "castor; arandi; erandi; अरंडी; एरंडी; ஆமணக்கு"},
	{[]string{"Cotton"}, "kapas; kapus; paruthi; कपास; कापूस; பருத்தி"},
	{[]string{"Copra"}, "khopra; kopra; kopparai; खोपरा; கொப்பரை"},
	{[]string{"Turmeric"}, "haldi; halad; manjal; हल्दी; हळद; மஞ்சள்"},
	{[]string{"Cummin Seed(Jeera)"}, "cumin; cumin seed; jeera; zeera; jira; jeeragam; seeragam; जीरा; जिरे; சீரகம்"},
	{[]string{"Black pepper"}, "kali mirch; pepper; milagu; काली मिर्च; மிளகு"},
	{[]string{"Tamarind Fruit"}, "tamarind; imli; puli; इमली; चिंच; புளி"},
	{[]string{"Gur(Jaggery)"}, "jaggery; gur; gud; vellam; गुड़; गूळ; வெல்லம்"},
	{[]string{"Arecanut(Betelnut/Supari)"}, "arecanut; areca nut; betel nut; supari; pakku; सुपारी; பாக்கு"},
	{[]string{"Sweet Potato"}, "shakarkand; shakarkandi; sakkaravalli kizhangu; शकरकंद; रताळे; சர்க்கரைவள்ளிக் கிழங்கு"},
	{[]string{"Tapioca"}, "cassava; kappa; maravalli kizhangu; மரவள்ளிக் கிழங்கு"},
	{[]string{"Colacasia"}, "arbi; arvi; taro; taro root; seppankizhangu; अरबी; சேப்பங்கிழங்கு"},
	{[]string{"Elephant Yam(Suran)/Amorphophallus"}, "elephant yam; elephant foot yam; suran; jimikand; senai kizhangu; senaikizhangu; सूरन; जिमीकंद; சேனைக்கிழங்கு"},
	{[]string{"Little gourd(Kundru)"}, "little gourd; ivy gourd; kundru; tindora; tendli; kovakkai; कुंदरू; तोंडली; கோவைக்காய்"},
	{[]string{"Pointed gourd(Parval)"}, "pointed gourd; parwal; parval; potol; परवल"},
	{[]string{"Onion Green"}, "spring onion; green onion; hara pyaz; हरा प्याज; हरा प्याज़; வெங்காயத்தாள்"},
	{[]string{"Chow Chow"}, "chayote; chowchow; சௌசௌ"},
	{[]string{"Turnip"}, "shalgam; shaljam; शलजम; शलगम"},
	{[]string{"Mushroom"}, "khumb; kalan; मशरूम; காளான்"},
}

// mandiWords finds an alias entry by a folded word.
var mandiWords = func() map[string]int {
	words := map[string]int{}
	for i, entry := range mandiAliases {
		for _, word := range strings.Split(entry.words, ";") {
			words[foldCommodity(word)] = i
		}
	}
	return words
}()

// foldCommodity keeps only the letters, marks and digits of a name, in lower case, so
// "Paddy (Dhan)" and "paddy(dhan)" are one word.
func foldCommodity(name string) string {
	var out strings.Builder
	for _, r := range norm.NFC.String(strings.ToLower(name)) {
		if unicode.IsLetter(r) || unicode.IsMark(r) || unicode.IsDigit(r) {
			out.WriteRune(r)
		}
	}
	return out.String()
}

// mandiMatch says which commodity a requested name was taken for.
type mandiMatch struct {
	Asked string `json:"asked"`
	// Commodity is Agmarknet's name; absent when the name is not known here.
	Commodity string `json:"commodity,omitempty"`
	// LastReported is given when the commodity has no price on the day asked for.
	LastReported string   `json:"lastReported,omitempty"`
	Suggestions  []string `json:"suggestions,omitempty"`
}

// mandiNameBook resolves names against the commodities the data holds.
type mandiNameBook struct {
	names  []string
	exact  map[string]string // lower case -> name
	folded map[string]string // folded -> name
	base   map[string]string // folded name before its first bracket -> name; "" when several share it
}

func newMandiNameBook(names []string) *mandiNameBook {
	b := &mandiNameBook{names: names, exact: map[string]string{}, folded: map[string]string{}, base: map[string]string{}}
	sort.Strings(b.names)
	for _, name := range b.names {
		b.exact[strings.ToLower(name)] = name
		b.folded[foldCommodity(name)] = name
		head, _, _ := strings.Cut(name, "(")
		key := foldCommodity(head)
		if _, taken := b.base[key]; taken {
			name = ""
		}
		b.base[key] = name
	}
	return b
}

// known finds a name as Agmarknet writes it, whatever its case, spaces and brackets.
func (b *mandiNameBook) known(asked string) (string, bool) {
	asked = strings.TrimSpace(asked)
	if name, ok := b.exact[strings.ToLower(asked)]; ok {
		return name, true
	}
	key := foldCommodity(asked)
	name, ok := b.folded[key]
	return name, ok && key != ""
}

// find finds a commodity by its own name, then an everyday word, then the part of a name
// before its bracket, then any of those without a plural ending.
func (b *mandiNameBook) find(asked string) (string, bool) {
	if name, ok := b.known(asked); ok {
		return name, true
	}
	key := foldCommodity(asked)
	for _, word := range []string{key, strings.TrimSuffix(key, "s"), strings.TrimSuffix(key, "es")} {
		if word == "" {
			continue
		}
		if name, ok := b.folded[word]; ok {
			return name, true
		}
		if i, ok := mandiWords[word]; ok {
			for _, name := range mandiAliases[i].names {
				if known, ok := b.known(name); ok {
					return known, true
				}
			}
			return mandiAliases[i].names[0], true
		}
		if name := b.base[word]; name != "" {
			return name, true
		}
	}
	return "", false
}

// split reads the commodities asked for: the parameter may be repeated, and each value may
// hold several names with commas between them. Some of Agmarknet's names have commas of
// their own, so the longest run of parts that is a known name is taken as one.
func (b *mandiNameBook) split(values []string) []string {
	var out []string
	seen := map[string]bool{}
	add := func(name string) {
		if name = strings.TrimSpace(name); name != "" && !seen[strings.ToLower(name)] {
			seen[strings.ToLower(name)] = true
			out = append(out, name)
		}
	}
	for _, value := range values {
		if _, ok := b.find(value); ok || !strings.Contains(value, ",") {
			add(value)
			continue
		}
		parts := strings.Split(value, ",")
		for i := 0; i < len(parts); {
			taken := 1
			for n := min(len(parts)-i, 6); n > 1; n-- {
				if _, ok := b.known(strings.Join(parts[i:i+n], ",")); ok {
					taken = n
					break
				}
			}
			add(strings.Join(parts[i:i+taken], ","))
			i += taken
		}
	}
	return out
}

// suggest lists up to five commodities whose name, or a word for them, is close to a name
// that was not found.
func (b *mandiNameBook) suggest(asked string) []string {
	key := []rune(foldCommodity(asked))
	if len(key) < 3 {
		return nil
	}
	best := map[string]int{}
	score := func(name, word string) {
		w := []rune(foldCommodity(word))
		if len(w) < 3 {
			return
		}
		d := 0
		switch {
		case strings.Contains(string(w), string(key)), len(w) > 3 && strings.Contains(string(key), string(w)):
			d = 1
		default:
			if d = editDistance(key, w); d > max(1, len(key)/3) {
				return
			}
		}
		if old, ok := best[name]; !ok || d < old {
			best[name] = d
		}
	}
	for _, name := range b.names {
		score(name, name)
		head, _, _ := strings.Cut(name, "(")
		score(name, head)
	}
	for _, entry := range mandiAliases {
		for _, name := range entry.names {
			if known, ok := b.known(name); ok {
				for _, word := range strings.Split(entry.words, ";") {
					score(known, word)
				}
				break
			}
		}
	}
	out := make([]string, 0, len(best))
	for name := range best {
		out = append(out, name)
	}
	sort.Slice(out, func(i, j int) bool {
		if best[out[i]] != best[out[j]] {
			return best[out[i]] < best[out[j]]
		}
		return out[i] < out[j]
	})
	return out[:min(len(out), 5)]
}

// editDistance counts the letters to add, drop or change to turn one word into another.
func editDistance(a, b []rune) int {
	row := make([]int, len(b)+1)
	for j := range row {
		row[j] = j
	}
	for i, x := range a {
		diagonal := row[0]
		row[0] = i + 1
		for j, y := range b {
			cost := diagonal
			if x != y {
				cost++
			}
			diagonal = row[j+1]
			row[j+1] = min(cost, row[j]+1, row[j+1]+1)
		}
	}
	return row[len(b)]
}
