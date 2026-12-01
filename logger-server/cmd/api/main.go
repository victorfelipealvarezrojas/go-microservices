package main

import (
	"context"
	"fmt"
	"log"
	"logger/data"
	"net"
	"net/http"
	"net/rpc"
	"time"

	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

const (
	webPort  = "80"
	rpcPort  = "5001"
	mongoURL = "mongodb://mongo:27017"
	gRpcPort = "50001"
)

var client *mongo.Client

type Config struct {
	Models data.Models
}

func main() {

	mongoClient, err := connectToMongo()
	if err != nil {
		log.Panic(err)
	}

	client = mongoClient

	//context to disconect
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	// close connect
	defer func() {
		if err = client.Disconnect(ctx); err != nil {
			panic(err)
		}
	}()

	app := Config{
		Models: data.New(client),
	}

	// register RPC Server
	err = rpc.Register(new(RPCServer))

	go app.rpcListen()

	log.Println("Starting Server port:", webPort)
	srv := &http.Server{
		Addr:    fmt.Sprintf(":%s", webPort),
		Handler: app.routes(),
	}

	err = srv.ListenAndServe()
	if err != nil {
		log.Panic(err)
	}
}

func (c *Config) rpcListen() error {
	log.Println("Starting RPC server on port ", rpcPort)
	//  abre un socket TCP — solo reserva el puerto y espera. No acepta nada todavía. Es el equivalente de poner la oreja en la puerta.
	listen, err := net.Listen("tcp", fmt.Sprintf("0.0.0.0:%s", rpcPort))
	if err != nil {
		return err
	}
	defer listen.Close()

	for {
		//  bloquea hasta que llega una nueva conexión. Cuando llega, devuelve un net.Conn (una conexión concreta con ese cliente).
		rpcConn, err := listen.Accept()
		if err != nil {
			continue
		}
		// solo sabe hablar el protocolo RPC sobre una conexión ya establecida. No sabe nada de TCP, puertos, ni aceptar conexiones nuevas. 		// Necesita que alguien le pase un net.Conn listo
		go rpc.ServeConn(rpcConn)
	}
}

func connectToMongo() (*mongo.Client, error) {

	clientOptions := options.Client().ApplyURI(mongoURL)
	clientOptions.SetAuth(options.Credential{
		Username: "admin",
		Password: "password",
	})

	cnn, err := mongo.Connect(context.TODO(), clientOptions)
	if err != nil {
		log.Println("Error Connecting:", err)
		return nil, err
	}

	return cnn, nil

}
