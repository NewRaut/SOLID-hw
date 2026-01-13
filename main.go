package main

import (
	"fmt"
	"log"

	_ "modernc.org/sqlite" // Pure-Go SQLite
)

// ==================== Интерфейсы (ISP, DIP) ====================

// RepositoryWriter интерфейс для записи в репозиторий (ISP)
type RepositoryWriter interface {
	Create(order Order) error
}

// RepositoryReader интерфейс для чтения из репозитория (ISP)
type RepositoryReader interface {
	FindByID(id int) (*Order, error)
	FindAll() ([]Order, error)
}

// RepositoryInitializer интерфейс для инициализации репозитория (ISP)
type RepositoryInitializer interface {
	Initialize() error
}

// Notifier интерфейс для отправки уведомлений (ISP, LSP)
type Notifier interface {
	Send(recipient, message string) error
}

// Repository объединяет интерфейсы для работы с хранилищем (ISP)
type Repository interface {
	RepositoryWriter
	RepositoryReader
	RepositoryInitializer
}

// ==================== Модель данных ====================

type Order struct {
	ID       int
	Customer string
	Products []string
	Total    float64
	Status   string
}

// ==================== In-Memory репозиторий (без SQLite) ====================

// MemoryRepository реализация репозитория в памяти
type MemoryRepository struct {
	orders []Order
	nextID int
}

// NewMemoryRepository создает новый in-memory репозиторий
func NewMemoryRepository() *MemoryRepository {
	return &MemoryRepository{
		orders: make([]Order, 0),
		nextID: 1,
	}
}

// Initialize инициализирует репозиторий
func (r *MemoryRepository) Initialize() error {
	fmt.Println("In-memory репозиторий инициализирован")
	return nil
}

// Create сохраняет заказ в памяти
func (r *MemoryRepository) Create(order Order) error {
	order.ID = r.nextID
	r.nextID++
	r.orders = append(r.orders, order)

	fmt.Printf("Заказ сохранен в памяти: ID=%d, Customer=%s, Total=%.2f\n",
		order.ID, order.Customer, order.Total)

	return nil
}

// FindByID находит заказ по ID
func (r *MemoryRepository) FindByID(id int) (*Order, error) {
	for _, order := range r.orders {
		if order.ID == id {
			return &order, nil
		}
	}
	return nil, fmt.Errorf("заказ с ID %d не найден", id)
}

// FindAll возвращает все заказы
func (r *MemoryRepository) FindAll() ([]Order, error) {
	return r.orders, nil
}

// ==================== Реализация отправителей уведомлений ====================

// EmailSender отправляет email уведомления (SRP, LSP)
type EmailSender struct{}

// Send отправляет email (SRP)
func (e *EmailSender) Send(recipient, message string) error {
	fmt.Printf("📧 Email отправлен клиенту %s: %s\n", recipient, message)
	return nil
}

// SMSSender отправляет SMS уведомления (SRP, LSP, OCP)
type SMSSender struct{}

// Send отправляет SMS (SRP)
func (s *SMSSender) Send(recipient, message string) error {
	fmt.Printf("📱 SMS отправлено клиенту %s: %s\n", recipient, message)
	return nil
}

// PushNotificationSender отправляет push уведомления (OCP)
type PushNotificationSender struct{}

// Send отправляет push уведомление (OCP)
func (p *PushNotificationSender) Send(recipient, message string) error {
	fmt.Printf("🔔 Push-уведомление отправлено клиенту %s: %s\n", recipient, message)
	return nil
}

// ==================== Сервис заказов ====================

// OrderService сервис для работы с заказами (SRP, DIP)
type OrderService struct {
	repo    RepositoryWriter
	notifer Notifier
}

// NewOrderService создает новый сервис заказов
func NewOrderService(repo RepositoryWriter, notifier Notifier) *OrderService {
	return &OrderService{
		repo:    repo,
		notifer: notifier,
	}
}

// CreateOrder создает новый заказ (SRP)
func (s *OrderService) CreateOrder(customer string, products []string, total float64) (*Order, error) {
	// Создаем заказ
	order := Order{
		Customer: customer,
		Products: products,
		Total:    total,
		Status:   "pending",
	}

	// Сохраняем в репозитории
	if err := s.repo.Create(order); err != nil {
		return nil, err
	}

	// Отправляем уведомление
	message := fmt.Sprintf("Ваш заказ на сумму %.2f успешно создан. Товары: %v", total, products)
	if err := s.notifer.Send(customer, message); err != nil {
		// Логируем ошибку, но не прерываем выполнение
		log.Printf("Ошибка отправки уведомления: %v", err)
	}

	return &order, nil
}

// ==================== Composite Notifier ====================

// CompositeNotifier отправляет уведомления через несколько каналов (OCP)
type CompositeNotifier struct {
	senders []Notifier
}

// NewCompositeNotifier создает композитный отправитель
func NewCompositeNotifier(senders ...Notifier) *CompositeNotifier {
	return &CompositeNotifier{senders: senders}
}

// Send отправляет уведомления через все зарегистрированные каналы
func (c *CompositeNotifier) Send(recipient, message string) error {
	for i, sender := range c.senders {
		fmt.Printf("Отправка через канал %d...\n", i+1)
		if err := sender.Send(recipient, message); err != nil {
			log.Printf("Ошибка отправки через канал %d: %v", i+1, err)
		}
	}
	return nil
}

// ==================== Logging Decorator ====================

// LoggingNotifier декоратор для логирования уведомлений (OCP)
type LoggingNotifier struct {
	notifier Notifier
}

// NewLoggingNotifier создает декоратор с логированием
func NewLoggingNotifier(notifier Notifier) *LoggingNotifier {
	return &LoggingNotifier{notifier: notifier}
}

// Send отправляет уведомление с логированием
func (l *LoggingNotifier) Send(recipient, message string) error {
	log.Printf("Начинаем отправку уведомления для %s", recipient)
	err := l.notifier.Send(recipient, message)
	if err != nil {
		log.Printf("Ошибка отправки уведомления: %v", err)
	} else {
		log.Printf("Уведомление для %s отправлено успешно", recipient)
	}
	return err
}

// ==================== Mock для тестирования ====================

// MockNotifier мок-отправитель для тестирования
type MockNotifier struct {
	SentMessages []string
}

// Send имитирует отправку уведомления
func (m *MockNotifier) Send(recipient, message string) error {
	msg := fmt.Sprintf("To: %s, Message: %s", recipient, message)
	m.SentMessages = append(m.SentMessages, msg)
	fmt.Printf("Мок: %s\n", msg)
	return nil
}

// MockRepository мок-репозиторий для тестирования
type MockRepository struct {
	CreatedOrders []Order
}

// Initialize имитирует инициализацию
func (m *MockRepository) Initialize() error {
	return nil
}

// Create имитирует создание заказа
func (m *MockRepository) Create(order Order) error {
	m.CreatedOrders = append(m.CreatedOrders, order)
	fmt.Printf("Мок: заказ создан для %s\n", order.Customer)
	return nil
}

// ==================== Основная функция ====================

func main() {
	fmt.Println("=== ДЕМОНСТРАЦИЯ SOLID ПРИНЦИПОВ ===")
	fmt.Println()

	// Создаем репозиторий
	repo := NewMemoryRepository()
	repo.Initialize()

	fmt.Println("\n=== Пример 1: Только Email уведомления ===")
	emailService := NewOrderService(repo, &EmailSender{})
	order1, _ := emailService.CreateOrder("Иван Иванов", []string{"Яблоки", "Бананы"}, 15.99)
	fmt.Printf("Создан заказ #%d\n", order1.ID)

	fmt.Println("\n=== Пример 2: Только SMS уведомления ===")
	smsService := NewOrderService(repo, &SMSSender{})
	order2, _ := smsService.CreateOrder("Петр Петров", []string{"Кофе", "Чай", "Печенье"}, 22.50)
	fmt.Printf("Создан заказ #%d\n", order2.ID)

	fmt.Println("\n=== Пример 3: Множественные уведомления (Email + SMS + Push) ===")
	compositeNotifier := NewCompositeNotifier(
		&EmailSender{},
		&SMSSender{},
		&PushNotificationSender{},
	)
	compositeService := NewOrderService(repo, compositeNotifier)
	order3, _ := compositeService.CreateOrder("Мария Сидорова", []string{"Молоко", "Хлеб", "Сыр", "Йогурт"}, 35.75)
	fmt.Printf("Создан заказ #%d\n", order3.ID)

	fmt.Println("\n=== Пример 4: Уведомления с логированием ===")
	loggingNotifier := NewLoggingNotifier(&EmailSender{})
	loggingService := NewOrderService(repo, loggingNotifier)
	order4, _ := loggingService.CreateOrder("Алексей Алексеев", []string{"Вода", "Сок"}, 8.99)
	fmt.Printf("Создан заказ #%d\n", order4.ID)

	fmt.Println("\n=== Пример 5: Использование моков для тестирования ===")
	mockNotifier := &MockNotifier{}
	mockRepo := &MockRepository{}
	testService := NewOrderService(mockRepo, mockNotifier)
	_, _ = testService.CreateOrder("Тестовый Клиент", []string{"Тестовый товар"}, 99.99)
	fmt.Printf("Создан тестовый заказ\n")
	fmt.Printf("Отправлено сообщений: %d\n", len(mockNotifier.SentMessages))
	fmt.Printf("Создано заказов: %d\n", len(mockRepo.CreatedOrders))

	fmt.Println("\n=== Проверка данных в репозитории ===")
	// Демонстрация чтения из репозитория
	orders, err := repo.FindAll()
	if err != nil {
		log.Printf("Ошибка получения заказов: %v", err)
	} else {
		fmt.Printf("Всего заказов в системе: %d\n", len(orders))
		for _, order := range orders {
			fmt.Printf("  Заказ #%d: %s - %.2f руб.\n",
				order.ID, order.Customer, order.Total)
		}
	}

	fmt.Println("\n=== ЗАВЕРШЕНО ===")
	fmt.Println("Все SOLID принципы успешно применены:")
	fmt.Println("✓ Single Responsibility Principle - каждый класс имеет одну обязанность")
	fmt.Println("✓ Open/Closed Principle - система расширяема без изменения существующего кода")
	fmt.Println("✓ Liskov Substitution Principle - все отправители взаимозаменяемы")
	fmt.Println("✓ Interface Segregation Principle - интерфейсы разделены по ответственности")
	fmt.Println("✓ Dependency Inversion Principle - зависимости внедряются через абстракции")
}
