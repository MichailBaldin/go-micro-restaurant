package kafka

import "strings"

type Config struct {
	Brokers       []string
	CookTaskTopic string
	CookDoneTopic string
	GroupID       string
}

func NewConfig(brokersCSV, cookTasksTopic, cookDoneTopic, groupID string) Config {
	brokers := make([]string, 0, 4)
	for _, broker := range strings.Split(brokersCSV, ",") {
		broker = strings.TrimSpace(broker)
		if broker != "" {
			brokers = append(brokers, broker)
		}
	}
	return Config{
		Brokers:       brokers,
		CookTaskTopic: cookTasksTopic,
		CookDoneTopic: cookDoneTopic,
		GroupID:       groupID,
	}
}
