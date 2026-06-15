package main

import (
	"fmt"
	"io"
	"net/http"
	"strings"
	"sync"

	"github.com/PuerkitoBio/goquery"
)

type Product struct {
	Title  string
	Price  string
	Weight string
	URL    string
}

type SiteParser interface {
	Parse(html string) []Product
}

/*
https://4lapy.ru/catalog/sobaki/korm-sobaki/sukhoy-korm-sobaki/brand-proplan/?weight_netto=FilterFrom_10&pet_age=dlya_vzroslyh_1_6_let&flavour=govyadina+yagnenok
https://www.petshop.ru/catalog/dogs/food/suhoi-korm-dlya-sobak/?p=2%3A783%7C-1%3A32%7C4%3A834%2C795&weight%5Bmin%5D=10000&weight%5Bmax%5D=14000
https://www.bethowen.ru/catalogue/dogs/korma/syxoi/filter/brand-is-pro_plan/new_age-is-adult/new_taste-is-beef-or-yagnenok/weight_number-from-10/apply/
нужно брать цену, вес от 12кг (меньше не берем), ссылку
*/

func main() {
	urls := []string{
		"https://4lapy.ru/catalog/sobaki/korm-sobaki/sukhoy-korm-sobaki/brand-proplan/?weight_netto=FilterFrom_10&pet_age=dlya_vzroslyh_1_6_let&flavour=govyadina+yagnenok",
	}

	parserFP := FourPawsParser{}

	var wg sync.WaitGroup

	ch := make(chan Product, 100)

	for _, food := range urls {
		wg.Add(1)
		go worker(food, ch, &wg, parserFP)
	}
	wg.Wait()
	close(ch)

	for food := range ch {
		fmt.Printf("%s  -  %s\n", food.Title, food.Price)
	}
}

func fetchHTML(url string) (string, error) {
	resp, err := http.Get(url)

	if err != nil {
		return "", err
	}

	defer resp.Body.Close()

	bodyBytes, err := io.ReadAll(resp.Body)

	if err != nil {
		fmt.Println("Ошибка чтения")
		return "", err
	}

	return string(bodyBytes), nil
}

type BethowenParser struct{}

func (bp BethowenParser) Parse(html string) []Product {
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(html))
	if err != nil {
		fmt.Println("Ошибка создания документа для парсинга:", err)
		return nil
	}

	var allProducts []Product

	// Используем короткий и надежный селектор для карточек товара
	doc.Find("CategoryLayout_contentContainer__SU3FL").Each(func(i int, s *goquery.Selection) {
		// Вытаскиваем название корма
		title := s.Find("CardProduct_root__2FIkl").Text()
		title = strings.TrimSpace(title) // Убираем лишние пробелы по краям

		currentProduct := Product{Title: title}
		allProducts = append(allProducts, currentProduct)
	})

	return allProducts
}

type FourPawsParser struct{}

func (fp FourPawsParser) Parse(html string) []Product {
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(html))
	if err != nil {
		fmt.Println("Ошибка создания документа для парсинга:", err)
		return nil
	}

	var allProducts []Product
	
	// Создаем карту для отслеживания уже добавленных товаров
	// Ключом будет название корма (string), значением — булево (bool)
	seen := make(map[string]bool)

	doc.Find("#id_product_list_root div").Each(func(i int, s *goquery.Selection) {
		title := s.Find("[class^='CardProduct_productNameInner']").Text()
		title = strings.TrimSpace(title)

		price := s.Find(".text-price-big").Text()
		price = strings.TrimSpace(price)

		// Проверяем: если название не пустое И мы его еще НЕ видели в нашей карте
		if len(title) > 0 && !seen[title] {
			// Отмечаем в карте, что этот товар мы теперь знаем
			seen[title] = true
			
			// Добавляем чистый товар в слайс
			allProducts = append(allProducts, Product{Title: title, Price: price})
		}
	})

	return allProducts
}


func worker(url string, ch chan Product, wg *sync.WaitGroup, parser SiteParser) {
	defer wg.Done()

	bodyToStr, err := fetchHTML(url)
	if err != nil {
		fmt.Println("Ошибка в получении данных", err)
		return
	}

	resultParse := parser.Parse(bodyToStr)

	for _, food := range resultParse {
		ch <- food
	}
}
