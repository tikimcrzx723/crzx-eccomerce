package services

import (
	"errors"
	"fmt"

	"github.com/tikimcrzx723/crzx-eccomerce/internal/dto"
	"github.com/tikimcrzx723/crzx-eccomerce/internal/models"
	"gorm.io/gorm"
)

type OrderService struct {
	db *gorm.DB
}

// NewOrderService creates the order service type
func NewOrderService(db *gorm.DB) *OrderService {
	return &OrderService{db: db}
}

func (s *OrderService) CreateOrder(userID uint) (*dto.OrderResponse, error) {
	var orderResponse *dto.OrderResponse

	err := s.db.Transaction(func(tx *gorm.DB) error {
		var cart models.Cart
		if err := tx.Preload("CartItems.Product").Where("user_id = ?", userID).First(&cart).Error; err != nil {
			return errors.New("cart not found")
		}

		if len(cart.CartItems) == 0 {
			return errors.New("cart is empty")
		}

		// Calculate total and validate stock
		var totalAmount float64
		var orderItems []models.OrderItem
		for i := range cart.CartItems {
			cartItem := &cart.CartItems[i]

			if cartItem.Product.Stock < cartItem.Quantity {
				return fmt.Errorf("insufficient stock for product: %s", cartItem.Product.Name)
			}

			itemTotal := float64(cartItem.Quantity) * cartItem.Product.Price
			totalAmount += itemTotal

			orderItems = append(orderItems, models.OrderItem{
				ProductID: cartItem.ProductID,
				Quantity:  cartItem.Quantity,
				Price:     cartItem.Product.Price,
			})

			cartItem.Product.Stock -= cartItem.Quantity
			if err := tx.Save(&cartItem.Product).Error; err != nil {
				return err
			}

			// Create order
			order := models.Order{
				UserID:      userID,
				Status:      models.OrderStatusPending,
				TotalAmount: totalAmount,
				OrderItems:  orderItems,
			}

			if err := tx.Create(&order).Error; err != nil {
				return err
			}

			// Clear cart
			if err := tx.Where("cart_id = ?", cart.ID).Delete(&models.CartItem{}).Error; err != nil {
				return err
			}

			response, err := s.gerOrderResponse(tx, order.ID)
			if err != nil {
				return err
			}

			orderResponse = response

			return nil
		}

		return nil
	})

	if err != nil {
		return nil, err
	}

	return orderResponse, nil
}
