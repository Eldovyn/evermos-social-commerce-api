package utils

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
)

type Province struct {
	Id   string `json:"id"`
	Name string `json:"name"`
}

type Regency struct {
	Id         string `json:"id"`
	ProvinceId string `json:"province_id"`
	Name       string `json:"name"`
}

func FetchProvinces() ([]Province, error) {
	url := "https://www.emsifa.com/api-wilayah-indonesia/api/provinces.json"
	resp, err := http.Get(url)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	var provinces []Province
	err = json.Unmarshal(body, &provinces)
	if err != nil {
		return nil, err
	}

	return provinces, nil
}

func ValidateProvinceByName(name string) (*Province, error) {
	provinces, err := FetchProvinces()
	if err != nil {
		return nil, err
	}

	name = strings.ToLower(name)
	for _, prov := range provinces {
		if strings.ToLower(prov.Name) == name {
			return &prov, nil
		}
	}
	return nil, errors.New("nama provinsi tidak valid")
}

func FetchRegenciesByProvince(provinceId string) ([]Regency, error) {
	url := fmt.Sprintf("https://www.emsifa.com/api-wilayah-indonesia/api/regencies/%s.json", provinceId)
	resp, err := http.Get(url)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	var regencies []Regency
	err = json.Unmarshal(body, &regencies)
	if err != nil {
		return nil, err
	}

	return regencies, nil
}

func FindRegencyByName(provinceId, name string) (*Regency, error) {
	regencies, err := FetchRegenciesByProvince(provinceId)
	if err != nil {
		return nil, err
	}

	name = strings.ToLower(strings.TrimSpace(name))
	for _, reg := range regencies {
		regName := strings.ToLower(reg.Name)
		if strings.Contains(regName, name) {
			return &reg, nil
		}
	}
	return nil, errors.New("nama kota/kabupaten tidak ditemukan")
}
