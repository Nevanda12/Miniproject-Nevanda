package main

import (
	"fmt"
	"log"
	"net/http"
	"os"

	"go-ecommerce/config"
	"go-ecommerce/internal/entity"
	"go-ecommerce/internal/handler"
	"go-ecommerce/internal/middleware"
	"go-ecommerce/internal/repository"
	"go-ecommerce/internal/usecase"

	"github.com/gorilla/mux"
)

func main() {
	// 1. Setup Database
	config.ConnectDB()

	// Auto Migrate (Pastikan semua tabel terbentuk)
	config.DB.AutoMigrate(
		&entity.User{},
		&entity.Toko{},
		&entity.Category{},
		&entity.Product{},
		&entity.Address{},
		&entity.Transaction{},
		&entity.TransactionDetail{},
		&entity.ProductLog{},
	)

	// 2. Setup Dependency Injection (Layering)
	// Repository
	userRepo := repository.NewUserRepository(config.DB)
	categoryRepo := repository.NewCategoryRepository(config.DB)
	productRepo := repository.NewProductRepository(config.DB)
	trxRepo := repository.NewTransactionRepository(config.DB)
	addressRepo := repository.NewAddressRepository(config.DB)

	// Usecase
	authUsecase := usecase.NewAuthUsecase(userRepo)
	categoryUsecase := usecase.NewCategoryUsecase(categoryRepo)
	productUsecase := usecase.NewProductUsecase(productRepo, userRepo)
	addressUsecase := usecase.NewAddressUsecase(addressRepo)
	tokoUsecase := usecase.NewTokoUsecase(userRepo) // Service Toko

	// Handler
	authHandler := handler.NewAuthHandler(authUsecase)
	categoryHandler := handler.NewCategoryHandler(categoryUsecase)
	productHandler := handler.NewProductHandler(productUsecase)
	trxHandler := handler.NewTransactionHandler(trxRepo)
	addressHandler := handler.NewAddressHandler(addressUsecase)
	tokoHandler := handler.NewTokoHandler(tokoUsecase) // Handler Toko

	// 3. Setup Routing
	r := mux.NewRouter()
	r.StrictSlash(true)

	// CCTV: Custom 404 Handler untuk Debugging
	r.NotFoundHandler = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Printf("❌ 404 ERROR! URL: [%s] Method: [%s]\n", r.URL.Path, r.Method)
		http.Error(w, "404 Not Found: Path not registered", http.StatusNotFound)
	})

	api := r.PathPrefix("/api/v1").Subrouter()

	// Tidak butuh token
	api.HandleFunc("/register", authHandler.Register).Methods("POST")
	api.HandleFunc("/login", authHandler.Login).Methods("POST")
	api.PathPrefix("/uploads/").Handler(http.StripPrefix("/uploads/", http.FileServer(http.Dir("./uploads/"))))

	// === PROTECTED ROUTES (Butuh Token) ===
	protected := api.PathPrefix("").Subrouter()
	protected.Use(middleware.AuthMiddleware)

	// 1. Categories
	protected.HandleFunc("/categories", categoryHandler.Create).Methods("POST")
	protected.HandleFunc("/categories", categoryHandler.GetAll).Methods("GET")

	// 2. Products (Pagination & Filter)
	protected.HandleFunc("/products", productHandler.Create).Methods("POST")
	protected.HandleFunc("/products", productHandler.GetAll).Methods("GET")

	// 3. Transactions
	protected.HandleFunc("/transactions", trxHandler.Create).Methods("POST")

	// 4. Addresses & Provinces
	protected.HandleFunc("/addresses", addressHandler.Create).Methods("POST")
	protected.HandleFunc("/provinces", addressHandler.GetProvinces).Methods("GET")
	protected.HandleFunc("/cities/{id}", addressHandler.GetCities).Methods("GET")

	// 5. User Profile
	protected.HandleFunc("/users", authHandler.UpdateProfile).Methods("PUT")

	// 6. Toko Service
	protected.HandleFunc("/tokos", tokoHandler.Update).Methods("PUT")
	protected.HandleFunc("/my-toko", tokoHandler.GetMyToko).Methods("GET")

	// 4. Print Route List (Debugger)
	fmt.Println("🔍 ROUTE LIST:")
	r.Walk(func(route *mux.Route, router *mux.Router, ancestors []*mux.Route) error {
		tpl, err := route.GetPathTemplate()
		if err == nil {
			methods, _ := route.GetMethods()
			fmt.Printf("✅ MAPPED: %s %v\n", tpl, methods)
		}
		return nil
	})

	// 5. Jalankan Server
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	fmt.Printf("\n🔥 Server running on port %s\n", port)
	if err := http.ListenAndServe(":"+port, r); err != nil {
		log.Fatal(err)
	}
}
