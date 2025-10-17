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
	// реализуйте добавление строки в таблицу parcel, используйте данные из переменной p

	// верните идентификатор последней добавленной записи
	res, err := db.Exec("INSERT INTO parcel (number, client, status, address, created_at) VALUES (:number, :client, :status, :address, :created_at);",
		sql.Named("number", p.Number),
		sql.Named("client", p.Client),
		sql.Named("status", p.Status),
		sql.Named("address", p.Address),
		sql.Named("created at", p.CreatedAt))
	if err != nil {
		return 0, err
	}
	id, err := res.LastInsertId()
	if err != nil {
		return 0, err
	}
	return int(id), nil
}

func (s ParcelStore) Get(number int) (Parcel, error) {
	// реализуйте чтение строки по заданному number
	// здесь из таблицы должна вернуться только одна строка
	res := "SELECT * FROM parcel WHERE number = ?"
	row := s.db.QueryRow(res, number)

	var (
		address string
		client  int
		status  string
		created string
	)
	err := row.Scan(&address, &client, &status, &created)
	if err != nil {
		return Parcel{}, err
	}

	// заполните объект Parcel данными из таблицы
	p := Parcel{
		Number:    number,
		Address:   address,
		Client:    client,
		Status:    status,
		CreatedAt: created,
	}

	return p, nil
}

func (s ParcelStore) GetByClient(client int) ([]Parcel, error) {
	// реализуйте чтение строк из таблицы parcel по заданному client
	// здесь из таблицы может вернуться несколько строк
	ress := "SELECT * FROM parcel WHERE client = ?"
	rows, err := s.db.Query(ress, client)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	// заполните срез Parcel данными из таблицы
	var res []Parcel
	for rows.Next() {
		var (
			address string
			client  int
			status  string
			created string
		)
		err := row.Scan(&address, &client, &status, &created)
		if err != nil {
			return res, err
		}

		// заполните объект Parcel данными из таблицы
		p := Parcel{
			Number:    number,
			Address:   address,
			Client:    client,
			Status:    status,
			CreatedAt: created,
		}
		res = append(res, p)
	}
	return res, nil
}

func (s ParcelStore) SetStatus(number int, status string) error {
	// реализуйте обновление статуса в таблице parcel
	_, err := s.db.Exec("UPDATE parcel SET status = ? WHERE number = ?", status, number)
	if err != nil {
		return err
	}
	return nil
}

func (s ParcelStore) SetAddress(number int, address string) error {
	// реализуйте обновление адреса в таблице parcel
	// менять адрес можно только если значение статуса registered
	res := "SELECT * FROM parcel WHERE number = ?"
	row := s.db.QueryRow(res, number)
	var status string
	err := row.Scan(&status)
	if err != nil {
		return err
	}
	if status == ParcelStatusRegistered {
		_, err := s.db.Exec("UPDATE parcel SET address =? WHERE number = ?", address, number)
		if err != nil {
			return err
		}
	}
	return nil
}

func (s ParcelStore) Delete(number int) error {
	// реализуйте удаление строки из таблицы parcel
	// удалять строку можно только если значение статуса registered
	res := "SELECT * FROM parcel WHERE number = ?"
	row := s.db.QueryRow(res, number)
	var status string
	err := row.Scan(&status)
	if err != nil {
		return err
	}
	if status == ParcelStatusRegistered {
		_, err := s.db.Exec("DELETE parcel WHERE number = ?", number)
		if err != nil {
			return err
		}
	}
	return nil
}
