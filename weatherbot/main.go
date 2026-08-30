package main

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
	"strconv"

	"io"
	"net/http"
	"net/url"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
	"github.com/joho/godotenv"
)

var icon_map = map[string]string{
	  "01d": "☀️",   // clear sky day
    "01n": "🌙",   // clear sky night
    "02d": "⛅",   // few clouds day
    "02n": "☁️",   // few clouds night
    "03d": "☁️",   // scattered clouds day
    "03n": "☁️",   // scattered clouds night
    "04d": "☁️",   // broken clouds day
    "04n": "☁️",   // broken clouds night
    "09d": "🌧️",   // shower rain day
    "09n": "🌧️",   // shower rain night
    "10d": "🌦️",   // rain day
    "10n": "🌧️",   // rain night
    "11d": "⛈️",   // thunderstorm day
    "11n": "⛈️",   // thunderstorm night
    "13d": "❄️",   // snow day
    "13n": "❄️",   // snow night
    "50d": "🌫️",   // mist day
    "50n": "🌫️",   // mist night

}

type WeatherResponse struct {
    Name string `json:"name"`

    Main struct {
        Temp     float64 `json:"temp"`
        Humidity float64 `json:"humidity"`
    } `json:"main"`

    Weather []struct {
        Description string `json:"description"`
        Icon        string `json:"icon"`
    } `json:"weather"`

    Cod any `json:"cod"`
    Message string `json:"message"`
}

func toNum(v any) (float64, error) {
	switch v := v.(type) {
	case float64:
		return v, nil 
	case string:
		return strconv.ParseFloat(v, 64)
	default:
		return 0, fmt.Errorf("not a number: %T", v)
	}
}

func checkErr(err error) {
	if err != nil {
		log.Println(err)
		return
	}
}

func getWeather(weather WeatherResponse) (string) {
	city := weather.Name
	temp := weather.Main.Temp
	hum := weather.Main.Humidity
	weatherDesc := weather.Weather[0].Description
	weatherIcon := icon_map[weather.Weather[0].Icon]
	return fmt.Sprintf("City: %s\nTemperature: %g\nWeather: %s %s\nHumidity: %g%%\n",
											city, temp, weatherDesc, weatherIcon, hum)
}

func main() {

	err := godotenv.Load()
  if err != nil {
    log.Fatal("Error loading .env file")
  }

	bot, err := tgbotapi.NewBotAPI(os.Getenv("BOT_TOKEN"))
	checkErr(err)

	weatherApi := os.Getenv("WEATHER_API")
	bot.Debug = true

	log.Printf("Authorized on account %s", bot.Self.UserName)

	u := tgbotapi.NewUpdate(0)
	u.Timeout = 60

	updates := bot.GetUpdatesChan(u)

	for update := range updates {
		if update.Message != nil { // If we got a message
			log.Printf("[%s] %s", update.Message.From.UserName, update.Message.Text)
			city := url.QueryEscape(update.Message.Text)

			link := fmt.Sprintf("https://api.openweathermap.org/data/2.5/weather?q=%s&appid=%s&units=metric", city, weatherApi)		
			log.Print(link)

			resp, err := http.Get(link)
    	checkErr(err)

    	data, err := io.ReadAll(resp.Body)
			resp.Body.Close()
			checkErr(err)

			log.Printf("%s\n", data)

			var weather WeatherResponse
			err = json.Unmarshal(data, &weather)
			checkErr(err)

			var text string
			code, err := toNum(weather.Cod)	
			checkErr(err)
			
			if code >= 400 {
				text = fmt.Sprintf("Error: %s", weather.Message)
			} else {
				text = getWeather(weather)
			}
			msg := tgbotapi.NewMessage(update.Message.Chat.ID, text)
			msg.ReplyToMessageID = update.Message.MessageID
			_, err = bot.Send(msg)
			checkErr(err)
		}
	}
}
