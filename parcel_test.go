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

	// add
	// добавьте новую посылку в БД, убедитесь в отсутствии ошибки и наличии идентификатора

	num, err := store.Add(parcel)
	require.Nil(t, err)
	require.NotEmpty(t, num)

	// get
	// получите только что добавленную посылку, убедитесь в отсутствии ошибки
	// проверьте, что значения всех полей в полученном объекте совпадают со значениями полей в переменной parcel
	p, err := store.Get(num)
	assert.Nil(t, err)
	assert.Equal(t, parcel.Address, p.Address)
	assert.Equal(t, parcel.Client, p.Client)
	assert.Equal(t, parcel.CreatedAt, p.CreatedAt)
	assert.Equal(t, num, p.Number)
	assert.Equal(t, parcel.Status, p.Status)

	// delete
	// удалите добавленную посылку, убедитесь в отсутствии ошибки
	err = store.Delete(num)
	assert.Nil(t, err)
	// проверьте, что посылку больше нельзя получить из БД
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

	// add
	// добавьте новую посылку в БД, убедитесь в отсутствии ошибки и наличии идентификатора
	num, err := store.Add(parcel)
	require.Nil(t, err)
	require.NotEmpty(t, num)

	// set address
	// обновите адрес, убедитесь в отсутствии ошибки
	newAddress := "new test address"
	err = store.SetAddress(num, newAddress)
	require.Nil(t, err)

	// check
	// получите добавленную посылку и убедитесь, что адрес обновился
	p, err := store.Get(num)
	assert.Nil(t, err)
	assert.Equal(t, newAddress, p.Address)

	//удаления посылки чтоб не расширять БД
	err = store.Delete(num)
	assert.Nil(t, err)

}

// TestSetStatus проверяет обновление статуса
func TestSetStatus(t *testing.T) {
	// prepare
	db, err := sql.Open("sqlite", "tracker.db")
	require.Nil(t, err)
	defer db.Close()
	store := NewParcelStore(db)
	parcel := getTestParcel()

	// add
	// добавьте новую посылку в БД, убедитесь в отсутствии ошибки и наличии идентификатора
	num, err := store.Add(parcel)
	require.Nil(t, err)
	require.NotEmpty(t, num)

	// set status
	// обновите статус, убедитесь в отсутствии ошибки
	err = store.SetStatus(num, ParcelStatusDelivered)
	require.Nil(t, err)

	// check
	// получите добавленную посылку и убедитесь, что статус обновился

	p, err := store.Get(num)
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

	// add
	for i := 0; i < len(parcels); i++ {
		id, err := store.Add(parcels[i])
		require.Nil(t, err)
		require.NotEmpty(t, id)

		// обновляем идентификатор добавленной у посылки
		parcels[i].Number = id

		// сохраняем добавленную посылку в структуру map, чтобы её можно было легко достать по идентификатору посылки
		parcelMap[id] = parcels[i]
	}

	// get by client
	storedParcels, err := store.GetByClient(client)
	// убедитесь в отсутствии ошибки
	require.Nil(t, err)
	// убедитесь, что количество полученных посылок совпадает с количеством добавленных
	assert.Len(t, storedParcels, len(parcels))

	// check
	for _, parcel := range storedParcels {
		// в parcelMap лежат добавленные посылки, ключ - идентификатор посылки, значение - сама посылка
		// убедитесь, что все посылки из storedParcels есть в parcelMap
		// убедитесь, что значения полей полученных посылок заполнены верно
		p, err := store.Get(parcel.Number)
		par := parcelMap[parcel.Number]
		assert.Nil(t, err)
		assert.Equal(t, par.Address, p.Address)
		assert.Equal(t, par.Client, p.Client)
		assert.Equal(t, par.CreatedAt, p.CreatedAt)
		assert.Equal(t, par.Number, p.Number)
		assert.Equal(t, par.Status, p.Status)
	}

	//удаления посылки чтоб не расширять БД
	for _, parcel := range storedParcels {
		err = store.Delete(parcel.Number)
		assert.Nil(t, err)
	}
}
