package datastore

import (
	"log"
	"time"

	"github.com/couchbase/gocb/v2"
)

func ClientConnectCouchBase() (*gocb.Cluster, error) {
	connectionString := "couchbases://cb.lp8s3gndtd2k6t-g.cloud.couchbase.com"
	username := "notaryApp"
	password := "NotaryApp123_"
	bucketName := "logging"

	options := gocb.ClusterOptions{
		Authenticator: gocb.PasswordAuthenticator{
			Username: username,
			Password: password,
		},
	}

	// Sets a pre-configured profile called "wan-development" to help avoid latency issues
	if err := options.ApplyProfile(gocb.ClusterConfigProfileWanDevelopment); err != nil {
		log.Fatal(err)
	}

	// Initialize the Connection
	cluster, err := gocb.Connect(connectionString, options)
	if err != nil {
		log.Fatal(err)
	}

	// ✅ TAMBAHKAN: Tunggu cluster ready TERLEBIH DAHULU dengan timeout cukup
	log.Println("Waiting for cluster to be ready...")
	err = cluster.WaitUntilReady(30*time.Second, nil)
	if err != nil {
		log.Fatal("Cluster not ready:", err)
	}
	log.Println("Cluster is ready!")

	// Get a reference to the bucket
	bucket := cluster.Bucket(bucketName)

	// ✅ UBAH: Timeout bucket menjadi lebih lama (30-60 detik)
	log.Println("Waiting for bucket to be ready...")
	err = bucket.WaitUntilReady(30*time.Second, nil) // ← Ubah dari 5 detik ke 30 detik
	if err != nil {
		log.Fatal("Bucket not ready:", err)
	}

	log.Printf("Successfully connected to bucket: %s", bucketName)

	return cluster, nil
}
