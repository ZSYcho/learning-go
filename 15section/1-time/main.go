package main

import (
	"fmt"
	"time"
)

func main() {

	now := time.Now() // The current time
	fmt.Printf("Current Time: %v\n", now)
	fmt.Printf("Year: %d, Month: %d, Day: %d\n", now.Year(), now.Month(), now.Day())
	fmt.Printf("Hour: %d, Minute: %d, Second: %d\n", now.Hour(), now.Minute(), now.Second())
	fmt.Printf("Weekday: %s\n", now.Weekday())

	goLaunchDate := time.Date(2009, time.November, 10, 23, 0, 0, 0, time.UTC)
	fmt.Printf("%\nGo's approximate launch date (UTC): %s\n", goLaunchDate)

	oneSecond := time.Second
	fiveMinutes := 5 * time.Minute
	oneHourThirtyMinutes := (1 * time.Hour) + (30 * time.Minute)
	fmt.Printf("\nOne Second: %d\n", oneSecond)
	fmt.Printf("Five Minutes in nanoseconds: %d ns\n", fiveMinutes)
	fmt.Printf("Five minutes as string: %s\n", fiveMinutes.String())
	fmt.Printf("1h30m as string: %s\n", oneHourThirtyMinutes.String())

	futureTime := now.Add(2 * time.Hour)
	fmt.Printf("Current Tim + 2 hours: %s\n", futureTime)

	pastTime := now.Add(-30 * time.Minute)
	fmt.Printf("Current Tim - 30 minutes: %s\n", pastTime)

	durationSinceGoLaunch := now.Sub(goLaunchDate)
	fmt.Printf("Time since Go launch (approx): %s\n", durationSinceGoLaunch)
	fmt.Printf("Approx hours since Go launch: %0.f hours\n", durationSinceGoLaunch.Hours())

	if futureTime.After(now) {
		fmt.Println("futureTime is indeed after now.")
	}

	if pastTime.Before(now) {
		fmt.Println("pastTime is indeed before now.")
	}

	fmt.Println("\nSleeping for 5 seconds...")
	shortDuration := 5 * time.Second
	time.Sleep(shortDuration)

	fmt.Println("Awake after sleep")

}
