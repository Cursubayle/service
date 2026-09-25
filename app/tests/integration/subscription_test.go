//go:build integration

package integration

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/timurzdev/mentorship-test-task/internal/entity"
	"github.com/timurzdev/mentorship-test-task/internal/generated"
	househandler "github.com/timurzdev/mentorship-test-task/internal/handler/house"
	flatusecases "github.com/timurzdev/mentorship-test-task/internal/usecase/flat"
	houseusecases "github.com/timurzdev/mentorship-test-task/internal/usecase/house"
	notifierusecases "github.com/timurzdev/mentorship-test-task/internal/usecase/notifier"
	"github.com/timurzdev/mentorship-test-task/pkg/sender"
)

// Test_FlatHandle_CreatesNotificationForSubscriber проверяет, что при создании
// квартиры в доме, на который есть подписка, появляется запись в notification_outbox.
func Test_FlatHandle_CreatesNotificationForSubscriber(t *testing.T) {
	cleanupDatabase(t)

	house, err := testRepo.CreateHouse(testCtx, entity.House{
		Address: "Notify Street, 1",
		Year:    2020,
	})
	assert.NoError(t, err)

	err = testRepo.CreateSubscription(testCtx, house.ID, "subscriber@gmail.com")
	assert.NoError(t, err)

	flatUsecase := flatusecases.NewUsecase(testRepo)

	createdFlat, err := flatUsecase.Handle(testCtx, entity.Flat{
		HouseID: house.ID,
		Price:   3000000,
		Rooms:   2,
		Status:  entity.StatusCreated,
	})
	assert.NoError(t, err)
	assert.NotNil(t, createdFlat)

	notifications, err := testRepo.GetPendingNotifications(testCtx)
	assert.NoError(t, err)
	assert.Len(t, notifications, 1)
	assert.Equal(t, "subscriber@gmail.com", notifications[0].Email)
}

// Test_FlatHandle_MultipleSubscribers_CreatesNotificationForEach проверяет, что
// при нескольких подписчиках на дом создаётся по одной записи в notification_outbox
// на каждого, а не только для одного из них.
func Test_FlatHandle_MultipleSubscribers_CreatesNotificationForEach(t *testing.T) {
	cleanupDatabase(t)

	house, err := testRepo.CreateHouse(testCtx, entity.House{
		Address: "Notify Street, 4",
		Year:    2023,
	})
	assert.NoError(t, err)

	subscriberEmails := []string{
		"subscriber1@gmail.com",
		"subscriber2@gmail.com",
		"subscriber3@gmail.com",
	}
	for _, email := range subscriberEmails {
		err = testRepo.CreateSubscription(testCtx, house.ID, email)
		assert.NoError(t, err)
	}

	flatUsecase := flatusecases.NewUsecase(testRepo)

	createdFlat, err := flatUsecase.Handle(testCtx, entity.Flat{
		HouseID: house.ID,
		Price:   4000000,
		Rooms:   3,
		Status:  entity.StatusCreated,
	})
	assert.NoError(t, err)
	assert.NotNil(t, createdFlat)

	notifications, err := testRepo.GetPendingNotifications(testCtx)
	assert.NoError(t, err)
	assert.Len(t, notifications, len(subscriberEmails))

	notifiedEmails := make([]string, 0, len(notifications))
	for _, n := range notifications {
		notifiedEmails = append(notifiedEmails, n.Email)
	}
	assert.ElementsMatch(t, subscriberEmails, notifiedEmails)
}

// Test_FlatHandle_NoSubscribers_NoNotification проверяет, что без подписчиков
// на дом запись в notification_outbox не создаётся.
func Test_FlatHandle_NoSubscribers_NoNotification(t *testing.T) {
	cleanupDatabase(t)

	house, err := testRepo.CreateHouse(testCtx, entity.House{
		Address: "Empty Street, 2",
		Year:    2021,
	})
	assert.NoError(t, err)

	flatUsecase := flatusecases.NewUsecase(testRepo)

	_, err = flatUsecase.Handle(testCtx, entity.Flat{
		HouseID: house.ID,
		Price:   1000000,
		Rooms:   1,
		Status:  entity.StatusCreated,
	})
	assert.NoError(t, err)

	notifications, err := testRepo.GetPendingNotifications(testCtx)
	assert.NoError(t, err)
	assert.Len(t, notifications, 0)
}

// Test_NotifierSendPendingNotifications_MarksAsSent проверяет, что воркер
// в итоге помечает уведомление как отправленное. Sender.SendEmail случайно
// фейлит ~10% попыток, поэтому мы повторяем вызов так же, как это делал бы
// тикер в Run, пока уведомление не станет sent.
func Test_NotifierSendPendingNotifications_MarksAsSent(t *testing.T) {
	cleanupDatabase(t)

	err := testRepo.CreateNotification(testCtx, "worker-test@gmail.com", "test message")
	assert.NoError(t, err)

	notifierUsecase := notifierusecases.NewUsecase(testRepo, sender.New(), testContainer.GetLogger())

	const maxAttempts = 10
	sent := false
	for i := 0; i < maxAttempts && !sent; i++ {
		err = notifierUsecase.SendPendingNotifications(testCtx)
		assert.NoError(t, err)

		pending, err := testRepo.GetPendingNotifications(testCtx)
		assert.NoError(t, err)
		sent = len(pending) == 0
	}
	assert.True(t, sent, "notification should eventually be marked as sent")
}

// Test_HouseHandler_Subscribe проверяет HTTP-хендлер подписки: успешную
// подписку и 400 при повторной подписке того же email на тот же дом.
func Test_HouseHandler_Subscribe(t *testing.T) {
	cleanupDatabase(t)

	house, err := testRepo.CreateHouse(testCtx, entity.House{
		Address: "Handler Street, 3",
		Year:    2022,
	})
	assert.NoError(t, err)

	houseUsecase := houseusecases.NewUsecase(testRepo)
	houseHandler := househandler.NewHandler(houseUsecase, testContainer.GetLogger(), testContainer.GetRolesProvider())

	email := generated.Email("handler-subscriber@gmail.com")

	resp, err := houseHandler.Subscribe(testCtx, generated.PostHouseIdSubscribeRequestObject{
		Id:   house.ID,
		Body: &generated.PostHouseIdSubscribeJSONRequestBody{Email: email},
	})
	assert.NoError(t, err)
	_, ok := resp.(generated.PostHouseIdSubscribe200Response)
	assert.True(t, ok)

	resp, err = houseHandler.Subscribe(testCtx, generated.PostHouseIdSubscribeRequestObject{
		Id:   house.ID,
		Body: &generated.PostHouseIdSubscribeJSONRequestBody{Email: email},
	})
	assert.NoError(t, err)
	_, ok = resp.(generated.PostHouseIdSubscribe400Response)
	assert.True(t, ok)
}
