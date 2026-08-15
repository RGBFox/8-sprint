package main

import (
	"database/sql"
	"math/rand"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

var (
	// randSource источник псевдо случайных чисел.
	// Для повышения уникальности в качестве seed
	// используется текущее время в unix формате (в виде числа)
	randSource = rand.NewSource(time.Now().UnixNano())
	// randRange использует randSource для генерации случайных чисел
	randRange = rand.New(randSource)
)

// getTestParcel возвращает тестовую посылку
func getTestParcel() Parcel {
	return Parcel{
		Client:    1000,
		Status:    ParcelStatusRegistered,
		Address:   "test",
		CreatedAt: time.Now().UTC().Format(time.RFC3339),
	}
}

// TestAddGetDelete проверяет добавление, получение и удаление посылки
func TestAddGetDelete(t *testing.T) {
	// prepare
	db, err := sql.Open("sqlite", "tracker.db")
	require.Nil(t, err)
	defer db.Close()

	store := NewParcelStore(db)
	parcel := getTestParcel()

	num, err := store.Add(parcel)
	require.Nil(t, err)
	require.NotEmpty(t, num)

	p, err := store.Get(num)
	assert.Nil(t, err)
	parcel.Number = num
	assert.Equal(t, parcel, p)

	err = store.Delete(num)
	assert.Nil(t, err)

	_, err = store.Get(num)
	assert.Error(t, err)
}

// TestSetAddress проверяет обновление адреса
func TestSetAddress(t *testing.T) {
	// prepare
	db, err := sql.Open("sqlite", "tracker.db")
	require.Nil(t, err)
	defer db.Close()
	store := NewParcelStore(db)
	parcel := getTestParcel()

	num, err := store.Add(parcel)
	require.Nil(t, err)
	require.NotEmpty(t, num)

	newAddress := "new test address"
	err = store.SetAddress(num, newAddress)
	require.Nil(t, err)

	p, err := store.Get(num)
	assert.Nil(t, err)
	assert.Equal(t, newAddress, p.Address)

	//удаления посылки чтоб не расширять БД
	err = store.Delete(num)
	assert.Nil(t, err)

}

// TestSetStatus проверяет обновление статуса
func TestSetStatus(t *testing.T) {

	db, err := sql.Open("sqlite", "tracker.db")
	require.Nil(t, err)
	defer db.Close()
	store := NewParcelStore(db)
	parcel := getTestParcel()

	num, err := store.Add(parcel)
	require.Nil(t, err)
	require.NotEmpty(t, num)

	err = store.SetStatus(num, ParcelStatusDelivered)
	require.Nil(t, err)

	p, err := store.Get(num)
	assert.Nil(t, err)
	assert.Equal(t, ParcelStatusDelivered, p.Status)

	//удаления посылки чтоб не расширять БД
	err = store.SetStatus(num, ParcelStatusRegistered)
	assert.Nil(t, err)
	err = store.Delete(num)
	assert.Nil(t, err)

}

// TestGetByClient проверяет получение посылок по идентификатору клиента
func TestGetByClient(t *testing.T) {
	// prepare
	db, err := sql.Open("sqlite", "tracker.db")
	require.Nil(t, err)
	defer db.Close()
	store := NewParcelStore(db)

	parcels := []Parcel{
		getTestParcel(),
		getTestParcel(),
		getTestParcel(),
	}
	parcelMap := map[int]Parcel{}

	// задаём всем посылкам один и тот же идентификатор клиента
	client := randRange.Intn(10_000_000)
	parcels[0].Client = client
	parcels[1].Client = client
	parcels[2].Client = client

	for i := 0; i < len(parcels); i++ {
		id, err := store.Add(parcels[i])
		require.Nil(t, err)
		require.NotEmpty(t, id)

		parcels[i].Number = id

		parcelMap[id] = parcels[i]
	}

	storedParcels, err := store.GetByClient(client)

	require.Nil(t, err)

	assert.Len(t, storedParcels, len(parcels))

	for _, parcel := range storedParcels {
		assert.Equal(t, parcelMap[parcel.Number], parcel)
	}

	//удаления посылки чтоб не расширять БД
	for _, parcel := range storedParcels {
		err = store.Delete(parcel.Number)
		assert.Nil(t, err)
	}
}
