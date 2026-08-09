package eventsbasic

// EventInSecondFile lives in a different file from the main const block,
// to confirm ParseEvents scans every file in the package's syntax list,
// not just the first.
const EventInSecondFile LogEvent = "declared in a second file: {where}"
