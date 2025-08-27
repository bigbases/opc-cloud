package postgresql

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/11im/go-preprocess-amqp/model"
	"github.com/jasonlvhit/gocron"
	_ "github.com/lib/pq"
	"github.com/r3labs/diff"
)

func checkInfo(path string) model.GridInfo {
	var conf model.GridInfo
	data, err := os.ReadFile(path)
	if err != nil {
		log.Fatalf("cannot open gridinfo file : %v", err)
	}
	if err = json.Unmarshal(data, &conf); err != nil {
		log.Fatalf("cannot parse gridinfo file : %v", err)
	}
	return conf
}

func post(info model.GridInfo, cfg model.PostgresConfig) {
	timenow := time.Now().Unix()
	connStr := fmt.Sprintf("postgres://%v:%v@%v:%v/%v?sslmode=%v", cfg.User, cfg.Password, cfg.Host, cfg.Port, cfg.DB, cfg.SSL)
	db, err := sql.Open("postgres", connStr)
	defer db.Close()
	if err != nil {
		log.Fatalf("cannot connect to postgresql : %v", err)
	}

	Q := fmt.Sprintf("INSERT INTO changelog(SITEID, UNIXTIMESTAMP) values (%v,TO_TIMESTAMP(%v))",
		info.GridInfo.SiteId, timenow)
	err = db.QueryRow(Q).Err()
	if err != nil {
		log.Fatalf("cannot insert values into postgresql : %v", err)
	}

	Q = fmt.Sprintf("INSERT INTO gridinfo(SITEID,PLATFORMLAYERNUM,FIELDLAYERNUM,UNIXTIMESTAMP,NAME,BROKER_IP,PROTOCOL,SECURITY,CIPHERALGORITHM,ROUTINGKEY) VALUES (%v,%v,%v,TO_TIMESTAMP(%v),'%v','%v','%v','%v','%v','%v')",
		info.GridInfo.SiteId, info.GridInfo.EnergyPlatformNum, info.GridInfo.FieldDeviceNum, timenow, info.PlatformInfo.Name, info.PlatformInfo.Broker, info.PlatformInfo.Protocol, info.PlatformInfo.Security, info.PlatformInfo.Cipher, info.PlatformInfo.RoutingKey)
	err = db.QueryRow(Q).Err()
	if err != nil {
		log.Fatalf("cannot insert values into postgresql : %v", err)
	}

	for fidx := range info.FieldInfo {
		Q = fmt.Sprintf("INSERT INTO field(SITEID,UNIXTIMESTAMP,NAME,FIELDID) VALUES(%v,TO_TIMESTAMP(%v),'%v','%v')",
			info.GridInfo.SiteId, timenow, info.FieldInfo[fidx].Name, info.FieldInfo[fidx].FieldId)
		err = db.QueryRow(Q).Err()
		if err != nil {
			log.Fatalf("cannot insert values into postgresql : %v", err)
		}

		for idx := range info.FieldInfo[fidx].Components {
			Q = fmt.Sprintf("INSERT INTO components(SITEID,UNIXTIMESTAMP,COMPONENTS,FIELDID) VALUES(%v,TO_TIMESTAMP(%v),'%v','%v')",
				info.GridInfo.SiteId, timenow, info.FieldInfo[fidx].Components[idx], info.FieldInfo[fidx].FieldId)
			err = db.QueryRow(Q).Err()
			if err != nil {
				log.Fatalf("cannot insert values into postgresql : %v", err)
			}
		}

		for idx := range info.FieldInfo[fidx].Roles {
			Q = fmt.Sprintf("INSERT INTO roles (SITEID,UNIXTIMESTAMP,ROLE,FIELDID) VALUES(%v,TO_TIMESTAMP(%v),'%v','%v')",
				info.GridInfo.SiteId, timenow, info.FieldInfo[fidx].Roles[idx], info.FieldInfo[fidx].FieldId)
			err = db.QueryRow(Q).Err()
			if err != nil {
				log.Fatalf("cannot insert values into postgresql : %v", err)
			}
		}
	}
}

func catchDiff(origin *model.GridInfo, cfg model.Config) {
	new := checkInfo(cfg.PathConfig.Grid)
	changelog, _ := diff.Diff(*origin, new)

	if changelog != nil {
		*origin = new
		post(new, cfg.PostgresConfig)
	}
}

func UploadMetadata(cfg model.Config) {
	origin := checkInfo(cfg.PathConfig.Grid)
	gocron.Every(uint64(cfg.ServerConfig.Interval)).Seconds().Do(post, checkInfo(cfg.PathConfig.Grid), cfg.PostgresConfig)
	gocron.Every(5).Seconds().Do(catchDiff, &origin, cfg)
	<-gocron.Start()
}
