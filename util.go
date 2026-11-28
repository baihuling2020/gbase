package ebase

import (
	"github.com/baihuling2020/gbase/util/LinkTracking"
)

func (eb *Eb) initLinkTracking() {
	Producer := GetKafka(eb.Config.LinkTrack.KafkaProducerName)
	err := LinkTracking.InitLinkTracking(eb.Config, Producer)
	if err != nil {
		return
	}
}
