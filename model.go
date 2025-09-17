package main

import (
	"database/sql"
	"errors"
)

type product struct {
	ID       int     `json:"id"`
	Name     string  `json:"name"`
	Quantity int     `json:"quantity"`
	Price    float64 `json:"price"`
}

func getProducts(db *sql.DB) ([]product, error) {
	query := "SELECT id, name, quantity, price from products"
	rows, err := db.Query(query)

	if err != nil {
		return nil, err
	}

	products := []product{}

	for rows.Next() {
		var p product

		err := rows.Scan(&p.ID, &p.Name, &p.Quantity, &p.Price)

		if err != nil {
			return nil, err
		}

		products = append(products, p)
	}

	return products, nil
}

func (p *product) getProduct(db *sql.DB) error {
	query := "SELECT name, quantity, price from products where id=?"
	row := db.QueryRow(query, p.ID)
	err := row.Scan(&p.Name, &p.Quantity, &p.Price)

	if err != nil {
		return err
	}

	return nil
}

func (p *product) createProduct(db *sql.DB) error {
	query := "INSERT into products(name, quantity, price) values(?, ?, ?)"
	result, err := db.Exec(query, p.Name, p.Quantity, p.Price)

	if err != nil {
		return err
	}

	id, err := result.LastInsertId()
	if err != nil {
		return err
	}

	p.ID = int(id)

	return nil
}

func (p *product) updateProduct(db *sql.DB) error {
	var exists bool
	err := db.QueryRow("SELECT EXISTS(SELECT 1 FROM products WHERE id = ?)", p.ID).Scan(&exists)
	if err != nil {
		return err
	}
	if !exists {
		return errors.New("no such row exists")
	}

	query := "UPDATE products SET name = ?, quantity = ?, price = ? WHERE id = ?"
	_, err = db.Exec(query, p.Name, p.Quantity, p.Price, p.ID)
	return err
}

func (p *product) deleteProduct(db *sql.DB) error {
	var exists bool
	err := db.QueryRow("SELECT EXISTS(SELECT 1 FROM products WHERE id = ?)", p.ID).Scan(&exists)
	if err != nil {
		return err
	}
	if !exists {
		return errors.New("no such row exists")
	}

	query := "delete from products where id=?"
	_, err = db.Exec(query, p.ID)
	return err
}
