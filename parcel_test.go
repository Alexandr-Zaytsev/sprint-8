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
	db, err := sql.Open("sqlite", "tracker.db")
	require.NoError(t, err)
	defer db.Close()

	store := NewParcelStore(db)
	parcel := getTestParcel()

	num, err := store.Add(parcel)
	require.NotNil(t, num)
	require.NoError(t, err)

	parcel.Number = num

	parc, err := store.Get(num)
	require.NoError(t, err)
	assert.Equal(t, parcel, parc)

	err = store.Delete(num)
	require.NoError(t, err)

	parc, err = store.Get(num)
	require.ErrorIs(t, err, sql.ErrNoRows)
}

// TestSetAddress проверяет обновление адреса
func TestSetAddress(t *testing.T) {
	db, err := sql.Open("sqlite", "tracker.db")
	require.NoError(t, err)
	defer db.Close()

	store := NewParcelStore(db)
	parcel := getTestParcel()

	num, err := store.Add(parcel)
	require.NotNil(t, num)
	require.NoError(t, err)

	newAddress := "new test address"
	err = store.SetAddress(num, newAddress)
	require.NoError(t, err)

	parcel.Number = num
	parcel.Address = newAddress

	parc, err := store.Get(num)
	assert.Equal(t, parc, parcel)
}

// TestSetStatus проверяет обновление статуса
func TestSetStatus(t *testing.T) {
	db, err := sql.Open("sqlite", "tracker.db")
	require.NoError(t, err)
	defer db.Close()

	store := NewParcelStore(db)
	parcel := getTestParcel()

	num, err := store.Add(parcel)
	require.NotNil(t, num)
	require.NoError(t, err)

	err = store.SetStatus(num, ParcelStatusRegistered)

	parc, err := store.Get(num)
	assert.Equal(t, parc.Status, ParcelStatusRegistered)
}

// TestGetByClient проверяет получение посылок по идентификатору клиента
func TestGetByClient(t *testing.T) {
	db, err := sql.Open("sqlite", "tracker.db")
	require.NoError(t, err)
	defer db.Close()

	store := NewParcelStore(db)

	parcels := []Parcel{
		getTestParcel(),
		getTestParcel(),
		getTestParcel(),
	}
	parcelMap := map[int]Parcel{}

	client := randRange.Intn(10_000_000)
	parcels[0].Client = client
	parcels[1].Client = client
	parcels[2].Client = client

	for i := 0; i < len(parcels); i++ {
		id, err := store.Add(parcels[i])
		require.NotNil(t, id)
		require.NoError(t, err)

		parcels[i].Number = id

		parcelMap[id] = parcels[i]
	}

	storedParcels, err := store.GetByClient(client)
	require.NoError(t, err)

	assert.Len(t, parcels, len(storedParcels))

	for _, parcel := range storedParcels {
		parc := parcelMap[parcel.Number]
		_, ok := parcelMap[parcel.Number]
		assert.True(t, ok)
		assert.Equal(t, parc, parcel)
	}
}
