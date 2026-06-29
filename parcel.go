package main

import (
	"database/sql"
	"log"
)

type ParcelStore struct {
	db *sql.DB
}

func NewParcelStore(db *sql.DB) ParcelStore {
	return ParcelStore{db: db}
}

func (s ParcelStore) Add(p Parcel) (int, error) {
	res, err := s.db.Exec("insert into parcel (client, status, address, created_at) values (:client, :status, :address, :created_at)",
		sql.Named("client", p.Client),
		sql.Named("status", p.Status),
		sql.Named("address", p.Address),
		sql.Named("created_at", p.CreatedAt))

	if err != nil {
		log.Println(err)
		return 0, err
	}

	num, err := res.LastInsertId()
	if err != nil {
		log.Println(err)
		return 0, err
	}

	return int(num), nil
}

func (s ParcelStore) Get(number int) (Parcel, error) {
	row := s.db.QueryRow("select client, status, address, created_at from parcel where number = :number",
		sql.Named("number", number))

	p := Parcel{}
	err := row.Scan(&p.Client, &p.Status, &p.Address, &p.CreatedAt)
	if err != nil {
		log.Println(err)
		return Parcel{}, err
	}
	p.Number = number

	return p, nil
}

func (s ParcelStore) GetByClient(client int) ([]Parcel, error) {
	var res []Parcel
	rows, err := s.db.Query("select number, status, address, created_at from parcel where client = :client",
		sql.Named("client", client))
	if err != nil {
		log.Println(err)
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		parc := Parcel{}

		err := rows.Scan(&parc.Number, &parc.Status, &parc.Address, &parc.CreatedAt)
		if err != nil {
			log.Println(err)
			return nil, err
		}
		parc.Client = client
		res = append(res, parc)
	}
	if err := rows.Err(); err != nil {
		log.Println(err)
		return nil, err
	}

	return res, nil
}

func (s ParcelStore) SetStatus(number int, status string) error {
	_, err := s.db.Exec("update parcel set status = :status where number = :number",
		sql.Named("status", status), sql.Named("number", number))
	if err != nil {
		log.Println(err)
		return err
	}
	return nil
}

func (s ParcelStore) SetAddress(number int, address string) error {
	row := s.db.QueryRow("select status from parcel where number = :number",
		sql.Named("number", number))

	var status string
	err := row.Scan(&status)
	if err != nil {
		log.Println(err)
		return err
	}
	if status == ParcelStatusRegistered {
		_, err := s.db.Exec("update parcel set address = :address where number = :number",
			sql.Named("address", address), sql.Named("number", number))
		if err != nil {
			log.Println(err)
			return err
		}
		return nil
	}

	return nil
}

func (s ParcelStore) Delete(number int) error {
	row := s.db.QueryRow("select status from parcel where number = :number",
		sql.Named("number", number))

	var status string
	err := row.Scan(&status)
	if err != nil {
		log.Println(err)
		return err
	}
	if status == ParcelStatusRegistered {
		_, err := s.db.Exec("delete from parcel where number = :number",
			sql.Named("number", number))
		if err != nil {
			log.Println(err)
			return err
		}
		return nil
	}

	return nil
}
