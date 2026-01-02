package main

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math/rand"
	"net/http"
	"os"
	"pokedex/cleanInput"
	"pokedex/pokecache"
	"strings"
)

const (
	interval = 5
)

var pokeCache *pokecache.Cache = pokecache.NewCache(interval)
var pokedex = make(map[string]PokemonDetails)

type cliCommand struct {
	name        string
	description string
	callback    func(config *Config, args []string) error
}

type Config struct {
	Previous string
	Next     string
}

type PokemonResponse struct {
	Count    int            `json:"count"`
	Next     string         `json:"next"`
	Previous string         `json:"previous"`
	Results  []LocationArea `json:"results"`
}

type LocationArea struct {
	Url  string `json:"url"`
	Name string `json:"name"`
}

// location-area JSON's response
type LocationAreaPokemonEncounters struct {
	ID                   int                    `json:"id"`
	Name                 string                 `json:"name"`
	GameIndex            int                    `json:"game_index"`
	EncounterMethodRates []EncounterMethodRates `json:"encounter_method_rates"`
	Location             Location               `json:"location"`
	Names                []Names                `json:"names"`
	PokemonEncounters    []PokemonEncounters    `json:"pokemon_encounters"`
}
type EncounterMethod struct {
	Name string `json:"name"`
	URL  string `json:"url"`
}
type Version struct {
	Name string `json:"name"`
	URL  string `json:"url"`
}
type VersionDetailsRate struct {
	Rate    int     `json:"rate"`
	Version Version `json:"version"`
}
type EncounterMethodRates struct {
	EncounterMethod    EncounterMethod      `json:"encounter_method"`
	VersionDetailsRate []VersionDetailsRate `json:"version_details"`
}
type Location struct {
	Name string `json:"name"`
	URL  string `json:"url"`
}
type Language struct {
	Name string `json:"name"`
	URL  string `json:"url"`
}
type Names struct {
	Name     string   `json:"name"`
	Language Language `json:"language"`
}
type Pokemon struct {
	Name string `json:"name"`
	URL  string `json:"url"`
}
type Method struct {
	Name string `json:"name"`
	URL  string `json:"url"`
}
type EncounterDetails struct {
	MinLevel        int    `json:"min_level"`
	MaxLevel        int    `json:"max_level"`
	ConditionValues []any  `json:"condition_values"`
	Chance          int    `json:"chance"`
	Method          Method `json:"method"`
}
type VersionDetails struct {
	Version          Version            `json:"version"`
	MaxChance        int                `json:"max_chance"`
	EncounterDetails []EncounterDetails `json:"encounter_details"`
}
type PokemonEncounters struct {
	Pokemon        Pokemon          `json:"pokemon"`
	VersionDetails []VersionDetails `json:"version_details"`
}

// location-area JSON's response terminate

// Pokemon Pokedex Informations

type PokemonMetadata struct {
	Abilities              []Abilities     `json:"abilities"`
	BaseExperience         int             `json:"base_experience"`
	Cries                  Cries           `json:"cries"`
	Forms                  []Forms         `json:"forms"`
	GameIndices            []GameIndices   `json:"game_indices"`
	Height                 int             `json:"height"`
	HeldItems              []HeldItems     `json:"held_items"`
	ID                     int             `json:"id"`
	IsDefault              bool            `json:"is_default"`
	LocationAreaEncounters string          `json:"location_area_encounters"`
	Moves                  []Moves         `json:"moves"`
	Name                   string          `json:"name"`
	Order                  int             `json:"order"`
	PastAbilities          []PastAbilities `json:"past_abilities"`
	PastTypes              []any           `json:"past_types"`
	Species                Species         `json:"species"`
	Sprites                Sprites         `json:"sprites"`
	Stats                  []Stats         `json:"stats"`
	Types                  []Types         `json:"types"`
	Weight                 int             `json:"weight"`
}
type Ability struct {
	Name string `json:"name"`
	URL  string `json:"url"`
}
type Abilities struct {
	Ability  Ability `json:"ability"`
	IsHidden bool    `json:"is_hidden"`
	Slot     int     `json:"slot"`
}
type Cries struct {
	Latest string `json:"latest"`
	Legacy string `json:"legacy"`
}
type Forms struct {
	Name string `json:"name"`
	URL  string `json:"url"`
}
type PokemonVersion struct {
	Name string `json:"name"`
	URL  string `json:"url"`
}
type GameIndices struct {
	GameIndex int     `json:"game_index"`
	Version   Version `json:"version"`
}
type Item struct {
	Name string `json:"name"`
	URL  string `json:"url"`
}
type PokemonVersionDetails struct {
	Rarity  int            `json:"rarity"`
	Version PokemonVersion `json:"version"`
}
type HeldItems struct {
	Item           Item                    `json:"item"`
	VersionDetails []PokemonVersionDetails `json:"version_details"`
}
type Move struct {
	Name string `json:"name"`
	URL  string `json:"url"`
}
type MoveLearnMethod struct {
	Name string `json:"name"`
	URL  string `json:"url"`
}
type VersionGroup struct {
	Name string `json:"name"`
	URL  string `json:"url"`
}
type VersionGroupDetails struct {
	LevelLearnedAt  int             `json:"level_learned_at"`
	MoveLearnMethod MoveLearnMethod `json:"move_learn_method"`
	Order           any             `json:"order"`
	VersionGroup    VersionGroup    `json:"version_group"`
}
type Moves struct {
	Move                Move                  `json:"move"`
	VersionGroupDetails []VersionGroupDetails `json:"version_group_details"`
}
type Generation struct {
	Name string `json:"name"`
	URL  string `json:"url"`
}
type PastAbilities struct {
	Abilities  []Abilities `json:"abilities"`
	Generation Generation  `json:"generation"`
}
type Species struct {
	Name string `json:"name"`
	URL  string `json:"url"`
}
type DreamWorld struct {
	FrontDefault string `json:"front_default"`
	FrontFemale  any    `json:"front_female"`
}
type Home struct {
	FrontDefault     string `json:"front_default"`
	FrontFemale      any    `json:"front_female"`
	FrontShiny       string `json:"front_shiny"`
	FrontShinyFemale any    `json:"front_shiny_female"`
}
type OfficialArtwork struct {
	FrontDefault string `json:"front_default"`
	FrontShiny   string `json:"front_shiny"`
}
type Showdown struct {
	BackDefault      string `json:"back_default"`
	BackFemale       any    `json:"back_female"`
	BackShiny        string `json:"back_shiny"`
	BackShinyFemale  any    `json:"back_shiny_female"`
	FrontDefault     string `json:"front_default"`
	FrontFemale      any    `json:"front_female"`
	FrontShiny       string `json:"front_shiny"`
	FrontShinyFemale any    `json:"front_shiny_female"`
}
type Other struct {
	DreamWorld      DreamWorld      `json:"dream_world"`
	Home            Home            `json:"home"`
	OfficialArtwork OfficialArtwork `json:"official-artwork"`
	Showdown        Showdown        `json:"showdown"`
}
type RedBlue struct {
	BackDefault      string `json:"back_default"`
	BackGray         string `json:"back_gray"`
	BackTransparent  string `json:"back_transparent"`
	FrontDefault     string `json:"front_default"`
	FrontGray        string `json:"front_gray"`
	FrontTransparent string `json:"front_transparent"`
}
type Yellow struct {
	BackDefault      string `json:"back_default"`
	BackGray         string `json:"back_gray"`
	BackTransparent  string `json:"back_transparent"`
	FrontDefault     string `json:"front_default"`
	FrontGray        string `json:"front_gray"`
	FrontTransparent string `json:"front_transparent"`
}
type GenerationI struct {
	RedBlue RedBlue `json:"red-blue"`
	Yellow  Yellow  `json:"yellow"`
}
type Crystal struct {
	BackDefault           string `json:"back_default"`
	BackShiny             string `json:"back_shiny"`
	BackShinyTransparent  string `json:"back_shiny_transparent"`
	BackTransparent       string `json:"back_transparent"`
	FrontDefault          string `json:"front_default"`
	FrontShiny            string `json:"front_shiny"`
	FrontShinyTransparent string `json:"front_shiny_transparent"`
	FrontTransparent      string `json:"front_transparent"`
}
type Gold struct {
	BackDefault      string `json:"back_default"`
	BackShiny        string `json:"back_shiny"`
	FrontDefault     string `json:"front_default"`
	FrontShiny       string `json:"front_shiny"`
	FrontTransparent string `json:"front_transparent"`
}
type Silver struct {
	BackDefault      string `json:"back_default"`
	BackShiny        string `json:"back_shiny"`
	FrontDefault     string `json:"front_default"`
	FrontShiny       string `json:"front_shiny"`
	FrontTransparent string `json:"front_transparent"`
}
type GenerationIi struct {
	Crystal Crystal `json:"crystal"`
	Gold    Gold    `json:"gold"`
	Silver  Silver  `json:"silver"`
}
type Emerald struct {
	FrontDefault string `json:"front_default"`
	FrontShiny   string `json:"front_shiny"`
}
type FireredLeafgreen struct {
	BackDefault  string `json:"back_default"`
	BackShiny    string `json:"back_shiny"`
	FrontDefault string `json:"front_default"`
	FrontShiny   string `json:"front_shiny"`
}
type RubySapphire struct {
	BackDefault  string `json:"back_default"`
	BackShiny    string `json:"back_shiny"`
	FrontDefault string `json:"front_default"`
	FrontShiny   string `json:"front_shiny"`
}
type GenerationIii struct {
	Emerald          Emerald          `json:"emerald"`
	FireredLeafgreen FireredLeafgreen `json:"firered-leafgreen"`
	RubySapphire     RubySapphire     `json:"ruby-sapphire"`
}
type DiamondPearl struct {
	BackDefault      string `json:"back_default"`
	BackFemale       any    `json:"back_female"`
	BackShiny        string `json:"back_shiny"`
	BackShinyFemale  any    `json:"back_shiny_female"`
	FrontDefault     string `json:"front_default"`
	FrontFemale      any    `json:"front_female"`
	FrontShiny       string `json:"front_shiny"`
	FrontShinyFemale any    `json:"front_shiny_female"`
}
type HeartgoldSoulsilver struct {
	BackDefault      string `json:"back_default"`
	BackFemale       any    `json:"back_female"`
	BackShiny        string `json:"back_shiny"`
	BackShinyFemale  any    `json:"back_shiny_female"`
	FrontDefault     string `json:"front_default"`
	FrontFemale      any    `json:"front_female"`
	FrontShiny       string `json:"front_shiny"`
	FrontShinyFemale any    `json:"front_shiny_female"`
}
type Platinum struct {
	BackDefault      string `json:"back_default"`
	BackFemale       any    `json:"back_female"`
	BackShiny        string `json:"back_shiny"`
	BackShinyFemale  any    `json:"back_shiny_female"`
	FrontDefault     string `json:"front_default"`
	FrontFemale      any    `json:"front_female"`
	FrontShiny       string `json:"front_shiny"`
	FrontShinyFemale any    `json:"front_shiny_female"`
}
type GenerationIv struct {
	DiamondPearl        DiamondPearl        `json:"diamond-pearl"`
	HeartgoldSoulsilver HeartgoldSoulsilver `json:"heartgold-soulsilver"`
	Platinum            Platinum            `json:"platinum"`
}
type ScarletViolet struct {
	FrontDefault string `json:"front_default"`
	FrontFemale  any    `json:"front_female"`
}
type GenerationIx struct {
	ScarletViolet ScarletViolet `json:"scarlet-violet"`
}
type Animated struct {
	BackDefault      string `json:"back_default"`
	BackFemale       any    `json:"back_female"`
	BackShiny        string `json:"back_shiny"`
	BackShinyFemale  any    `json:"back_shiny_female"`
	FrontDefault     string `json:"front_default"`
	FrontFemale      any    `json:"front_female"`
	FrontShiny       string `json:"front_shiny"`
	FrontShinyFemale any    `json:"front_shiny_female"`
}
type BlackWhite struct {
	Animated         Animated `json:"animated"`
	BackDefault      string   `json:"back_default"`
	BackFemale       any      `json:"back_female"`
	BackShiny        string   `json:"back_shiny"`
	BackShinyFemale  any      `json:"back_shiny_female"`
	FrontDefault     string   `json:"front_default"`
	FrontFemale      any      `json:"front_female"`
	FrontShiny       string   `json:"front_shiny"`
	FrontShinyFemale any      `json:"front_shiny_female"`
}
type GenerationV struct {
	BlackWhite BlackWhite `json:"black-white"`
}
type OmegarubyAlphasapphire struct {
	FrontDefault     string `json:"front_default"`
	FrontFemale      any    `json:"front_female"`
	FrontShiny       string `json:"front_shiny"`
	FrontShinyFemale any    `json:"front_shiny_female"`
}
type XY struct {
	FrontDefault     string `json:"front_default"`
	FrontFemale      any    `json:"front_female"`
	FrontShiny       string `json:"front_shiny"`
	FrontShinyFemale any    `json:"front_shiny_female"`
}
type GenerationVi struct {
	OmegarubyAlphasapphire OmegarubyAlphasapphire `json:"omegaruby-alphasapphire"`
	XY                     XY                     `json:"x-y"`
}
type Icons struct {
	FrontDefault string `json:"front_default"`
	FrontFemale  any    `json:"front_female"`
}
type UltraSunUltraMoon struct {
	FrontDefault     string `json:"front_default"`
	FrontFemale      any    `json:"front_female"`
	FrontShiny       string `json:"front_shiny"`
	FrontShinyFemale any    `json:"front_shiny_female"`
}
type GenerationVii struct {
	Icons             Icons             `json:"icons"`
	UltraSunUltraMoon UltraSunUltraMoon `json:"ultra-sun-ultra-moon"`
}
type BrilliantDiamondShiningPearl struct {
	FrontDefault string `json:"front_default"`
	FrontFemale  any    `json:"front_female"`
}
type GenerationViii struct {
	BrilliantDiamondShiningPearl BrilliantDiamondShiningPearl `json:"brilliant-diamond-shining-pearl"`
	Icons                        Icons                        `json:"icons"`
}
type Versions struct {
	GenerationI    GenerationI    `json:"generation-i"`
	GenerationIi   GenerationIi   `json:"generation-ii"`
	GenerationIii  GenerationIii  `json:"generation-iii"`
	GenerationIv   GenerationIv   `json:"generation-iv"`
	GenerationIx   GenerationIx   `json:"generation-ix"`
	GenerationV    GenerationV    `json:"generation-v"`
	GenerationVi   GenerationVi   `json:"generation-vi"`
	GenerationVii  GenerationVii  `json:"generation-vii"`
	GenerationViii GenerationViii `json:"generation-viii"`
}
type Sprites struct {
	BackDefault      string   `json:"back_default"`
	BackFemale       any      `json:"back_female"`
	BackShiny        string   `json:"back_shiny"`
	BackShinyFemale  any      `json:"back_shiny_female"`
	FrontDefault     string   `json:"front_default"`
	FrontFemale      any      `json:"front_female"`
	FrontShiny       string   `json:"front_shiny"`
	FrontShinyFemale any      `json:"front_shiny_female"`
	Other            Other    `json:"other"`
	Versions         Versions `json:"versions"`
}
type Stat struct {
	Name string `json:"name"`
	URL  string `json:"url"`
}
type Stats struct {
	BaseStat int  `json:"base_stat"`
	Effort   int  `json:"effort"`
	Stat     Stat `json:"stat"`
}
type Type struct {
	Name string `json:"name"`
	URL  string `json:"url"`
}
type Types struct {
	Slot int  `json:"slot"`
	Type Type `json:"type"`
}

// Pokemon Pokedex Informations End

type PokemonDetails struct {
	Name string
	URL  string
	data []byte
}

func commandExit(config *Config, args []string) error {
	fmt.Println("Closing the Pokedex... Goodbye!")
	os.Exit(0)
	return nil
}

func commandHelp(config *Config, args []string) error {
	fmt.Println("Welcome to the Pokedex!\nUsage:\n\nhelp: Displays a help message\nexit: Exit the Pokedex")
	return nil
}

func commandMapB(config *Config, args []string) error {
	var pokemonResponse PokemonResponse
	isCache := false

	if _, ok := pokeCache.Cache[config.Previous]; ok {
		isCache = true
		if data, ok := pokeCache.Get(config.Previous); ok {
			err := json.Unmarshal(data, &pokemonResponse)
			if err != nil {
				return err
			}
		}
	}

	if !isCache {
		res, err := http.Get(config.Previous)
		if err != nil {
			return nil
		}

		data, err := io.ReadAll(res.Body)
		if err != nil {
			return err
		}

		err = json.Unmarshal(data, &pokemonResponse)
		if err != nil {
			return err
		}
		pokeCache.Add(config.Previous, data)
	}

	config.Next = pokemonResponse.Next
	config.Previous = pokemonResponse.Previous

	//for _, val := range pokemonResponse.Results {
	//	fmt.Println(val.Name)
	//}

	if isCache {
		fmt.Println("<------- CACHE ------>")
	} else {

		fmt.Println("<------- GET ------>")
	}
	return nil
}

func commandMap(config *Config, args []string) error {
	var pokemonResponse PokemonResponse
	isCache := false

	if _, ok := pokeCache.Cache[config.Next]; ok {
		isCache = true
		if data, ok := pokeCache.Get(config.Next); ok {
			err := json.Unmarshal(data, &pokemonResponse)
			if err != nil {
				return err
			}
		}
	}

	if !isCache {
		res, err := http.Get(config.Next)
		if err != nil {
			return err
		}

		data, err := io.ReadAll(res.Body)
		if err != nil {
			return err
		}
		pokeCache.Add(config.Next, data)

		err = json.Unmarshal(data, &pokemonResponse)
		if err != nil {
			return err
		}

	}

	config.Next = pokemonResponse.Next
	config.Previous = pokemonResponse.Previous

	//for _, val := range pokemonResponse.Results {
	//	fmt.Println(val.Name)
	//}

	if isCache {
		fmt.Println("<------- CACHE ------>")
	} else {

		fmt.Println("<------- GET ------>")
	}
	return nil
}

func commandExplore(config *Config, args []string) error {
	var pokemonsEncounteredByLocationArea LocationAreaPokemonEncounters
	baseUrl := "https://pokeapi.co/api/v2/location-area/"
	isCache := false

	if len(args) < 2 {
		return errors.New("Explore must have <area_name> as argument")
	}

	fmt.Println("Exploring", args[1]+"...")

	//fmt.Println("------>", pokeCache.Cache[args[1]])
	if _, ok := pokeCache.Cache[args[1]]; ok {
		isCache = true
		data, ok := pokeCache.Get(args[1])
		if !ok {
			return errors.New("Explore: cache: Pokemon informations not found")
		}
		if err := json.Unmarshal(data, &pokemonsEncounteredByLocationArea); err != nil {
			return err
		}

	}

	if !isCache {
		resp, err := http.Get(baseUrl + args[1])
		if err != nil {
			return err
		}
		defer resp.Body.Close()

		data, err := io.ReadAll(resp.Body)
		pokeCache.Add(args[1], data)
		if err != nil {
			return err
		}

		err = json.Unmarshal(data, &pokemonsEncounteredByLocationArea)
		if err != nil {
			return err
		}
	}

	fmt.Println("Found Pokemon:")
	for _, pokemonInformations := range pokemonsEncounteredByLocationArea.PokemonEncounters {
		fmt.Println("- ", pokemonInformations.Pokemon.Name)
	}

	if isCache {
		fmt.Println("from cache")
	} else {
		fmt.Println("NOT from cache")
	}
	return nil
}

func commandCatch(config *Config, args []string) error {

	if len(args) < 2 {
		return errors.New("<pokemon_name> argument is missing")
	}

	url := "https://pokeapi.co/api/v2/pokemon/" + args[1]
	resp, err := http.Get(url)
	if err != nil {
		return err

	}

	if resp.StatusCode != 200 {
		return errors.New("Pokemon not found")
	}

	fmt.Println("Throwing a Pokeball at", args[1]+"...")

	randomNumber := rand.Intn(100)
	if randomNumber < 50 {
		fmt.Println(args[1], "escaped!")
	}
	if randomNumber >= 50 {

		data, err := io.ReadAll(resp.Body)
		if err != nil {
			return err
		}

		pokedex[args[1]] = PokemonDetails{
			Name: args[1],
			URL:  url,
			data: data,
		}

		fmt.Println(args[1], "was caught")
	}

	return nil
}

func commandInspect(config *Config, args []string) error {
	if _, ok := pokedex[args[1]]; !ok {
		fmt.Println("You have not caught that pokemon")
		return errors.New("You have not caught that pokemon")
	}

	var pokemonMetadata PokemonMetadata
	err := json.Unmarshal(pokedex[args[1]].data, &pokemonMetadata)
	if err != nil {
		return err
	}

	fmt.Println("Name:", pokemonMetadata.Name)
	fmt.Println("Height:", pokemonMetadata.Height)
	fmt.Println("Weight:", pokemonMetadata.Weight)
	fmt.Println("Stats:")
	for _, elem := range pokemonMetadata.Stats {
		fmt.Printf("  - %s: %d\n", elem.Stat.Name, elem.BaseStat)
	}
	fmt.Println("Types:")
	for _, elem := range pokemonMetadata.Types {
		fmt.Printf("  - %s\n", elem.Type.Name)
	}
	return nil
}

func commandPokedex(config *Config, args []string) error {
	fmt.Println("Your Pokedex:")
	for _, value := range pokedex {
		fmt.Printf(" - %s\n", value.Name)
	}
	return nil
}

func main() {
	config := &Config{}

	url := "https://pokeapi.co/api/v2/location-area?offset=0&limit=20"

	config.Previous = ""
	config.Next = url

	commands := map[string]cliCommand{
		"exit": {
			name:        "exit",
			description: "Exit the Pokedex",
			callback:    commandExit,
		},
		"help": {
			name:        "help",
			description: "Welcome to the Pokedex!\nUsage:\n\nhelp: Displays a help message\nexit: Exit the Pokedex",
			callback:    commandHelp,
		},
		"map": {
			name:        "map",
			description: "Display the pokemon location-area",
			callback:    commandMap,
		},
		"mapb": {
			name:        "mapb",
			description: "Display the previous pokemon location-area",
			callback:    commandMapB,
		},
		"explore": {
			name:        "explore",
			description: "Explore the Pokemons of the area",
			callback:    commandExplore,
		},
		"catch": {
			name:        "catch",
			description: "Throw a Pokeball to catch the Pokemon",
			callback:    commandCatch,
		},
		"inspect": {
			name:        "inspect",
			description: "Inspect the details of a Pokemon",
			callback:    commandInspect,
		},
		"pokedex": {
			name:        "pokedex",
			description: "Show all the Pokemon from the Pokedex",
			callback:    commandPokedex,
		},
	}

	scanner := bufio.NewScanner(os.Stdin)
	fmt.Print("Pokedex > ")
	for scanner.Scan() {
		cleanedInput := cleanInput.CleanInput(scanner.Text())
		cmd := strings.ToLower(cleanedInput[0])
		if _, ok := commands[cmd]; ok {
			commands[cmd].callback(config, cleanedInput)
		} else {
			fmt.Println("Unknow command")
		}
		fmt.Print("Pokedex > ")
	}
}
