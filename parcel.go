package main

import (
	"database/sql"
	"fmt"
)

type ParcelStore struct {
	db *sql.DB
}

func NewParcelStore(db *sql.DB) ParcelStore {
	return ParcelStore{db: db}
}

func (s ParcelStore) Add(p Parcel) (int, error) {
	res, err := s.db.Exec("INSERT INTO parcel (client, status, address, created_at) VALUES (:Client, :Status, :Address, :CreatedAt)",
		sql.Named("Client", p.Client), sql.Named("Status", p.Status), sql.Named("Address", p.Address),
		sql.Named("CreatedAt", p.CreatedAt))
	if err != nil {
		fmt.Println(err)
		return 0, err
	}
	ID, err := res.LastInsertId()
	if err != nil {
		fmt.Println(err)
		return 0, err
	}
	return int(ID), nil
}

func (s ParcelStore) Get(number int) (Parcel, error) {
	p := Parcel{}
	row := s.db.QueryRow("SELECT number, client, status, address, created_at FROM parcel WHERE number = :Number", sql.Named("Number", number))
	err := row.Scan(&p.Number, &p.Client, &p.Status, &p.Address, &p.CreatedAt)
	if err != nil {
		fmt.Println(err)
		return Parcel{}, err
	}
	return p, nil
}

func (s ParcelStore) GetByClient(client int) ([]Parcel, error) {

	rows, err := s.db.Query("SELECT number, client, status, address, created_at FROM parcel WHERE client = :Client", sql.Named("Client", client))
	if err != nil {
		fmt.Println(err)
		return nil, err
	}
	defer rows.Close()

	var res []Parcel
	for rows.Next() {
		var p Parcel
		if err := rows.Scan(&p.Number, &p.Client, &p.Status, &p.Address, &p.CreatedAt); err != nil {
			fmt.Println(err)
			return nil, err
		}
		res = append(res, p)
	}
	if err := rows.Err(); err != nil {
		fmt.Println(err)
		return nil, err
	}
	return res, nil
}

func (s ParcelStore) SetStatus(number int, status string) error {
	_, err := s.db.Exec("UPDATE parcel SET status = :Status WHERE number = :Number", sql.Named("Number", number), sql.Named("Status", status))
	if err != nil {
		fmt.Println(err)
		return err
	}
	return nil
}

func (s ParcelStore) SetAddress(number int, address string) error {

	_, err := s.db.Exec("UPDATE parcel SET address = :Address WHERE number = :Number AND status = :Status", sql.Named("Address", address), sql.Named("Number", number), sql.Named("Status", ParcelStatusRegistered))
	if err != nil {
		fmt.Println(err)
		return err
	}

	return nil

}

func (s ParcelStore) Delete(number int) error {
	_, err := s.db.Exec("DELETE FROM parcel WHERE number = :Number AND status = :Status", sql.Named("Number", number), sql.Named("Status", ParcelStatusRegistered))
	if err != nil {
		fmt.Println(err)
		return err
	}
	return nil
}
