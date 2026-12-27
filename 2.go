package main

import (
	"bufio"
	"fmt"
	"math/rand"
	"os"
	"sync"
	"time"
)

type Car struct {
	brand string
	price int
	mileage int
	body string
	year int
}

func fits(car Car, priceFrom, priceTo, maxMileage, minYear int) bool {
	return car.price >= priceFrom && car.price <= priceTo &&
		car.mileage <= maxMileage && car.year >= minYear
}

func fillCars(cars []Car, rng *rand.Rand) {
	brands := []string{"Toyota", "BMW", "Audi", "Lada", "Kia", "Ford", "Skoda"}
	bodies := []string{"sedan", "hatchback", "SUV", "wagon", "coupe"}

	for i := range cars {
		cars[i].brand = brands[rng.Intn(len(brands))]
		cars[i].price = 300000 + rng.Intn(4700000)
		cars[i].mileage = rng.Intn(400000)
		cars[i].body = bodies[rng.Intn(len(bodies))]
		cars[i].year = 1995 + rng.Intn(32)
	}
}

func searchSingle(cars []Car, priceFrom, priceTo, maxMileage, minYear int) []Car {
	result := make([]Car, 0)

	for _, car := range cars {
		if fits(car, priceFrom, priceTo, maxMileage, minYear) {
			result = append(result, car)
		}
	}

	return result
}

func worker(cars []Car, from, to int, priceFrom, priceTo, maxMileage, minYear int) []Car {
	result := make([]Car, 0)

	for i := from; i < to; i++ {
		if fits(cars[i], priceFrom, priceTo, maxMileage, minYear) {
			result = append(result, cars[i])
		}
	}

	return result
}

func searchMulti(cars []Car, threadsCount, priceFrom, priceTo, maxMileage, minYear int) []Car {
	partial := make([][]Car, threadsCount)
	var wg sync.WaitGroup

	for t := 0; t < threadsCount; t++ {
		from := len(cars) * t / threadsCount
		to := len(cars) * (t + 1) / threadsCount

		wg.Add(1)
		go func(index, start, end int) {
			defer wg.Done()
			partial[index] = worker(cars, start, end, priceFrom, priceTo, maxMileage, minYear)
		}(t, from, to)
	}

	wg.Wait()

	result := make([]Car, 0)
	for i := 0; i < threadsCount; i++ {
		result = append(result, partial[i]...)
	}

	return result
}

func main() {
	reader := bufio.NewReader(os.Stdin)
	var n, threadsCount int
	var priceFrom, priceTo, maxMileage, minYear int

	fmt.Print("Размер массива: ")
	if _, err := fmt.Fscan(reader, &n); err != nil {
		fmt.Println("Ошибка ввода размера массива")
		return
	}
	fmt.Print("Количество потоков: ")
	if _, err := fmt.Fscan(reader, &threadsCount); err != nil {
		fmt.Println("Ошибка ввода количества потоков")
		return
	}
	fmt.Print("Цена от (Ц1): ")
	if _, err := fmt.Fscan(reader, &priceFrom); err != nil {
		fmt.Println("Ошибка ввода минимальной цены")
		return
	}
	fmt.Print("Цена до (Ц2): ")
	if _, err := fmt.Fscan(reader, &priceTo); err != nil {
		fmt.Println("Ошибка ввода максимальной цены")
		return
	}
	fmt.Print("Максимальный пробег (П): ")
	if _, err := fmt.Fscan(reader, &maxMileage); err != nil {
		fmt.Println("Ошибка ввода максимального пробега")
		return
	}
	fmt.Print("Минимальный год выпуска (Г): ")
	if _, err := fmt.Fscan(reader, &minYear); err != nil {
		fmt.Println("Ошибка ввода минимального года")
		return
	}

	if n <= 0 || threadsCount <= 0 || priceFrom > priceTo || maxMileage < 0 {
		fmt.Println("Неверные входные данные")
		return
	}

	cars := make([]Car, n)
	rng := rand.New(rand.NewSource(time.Now().UnixNano()))
	fillCars(cars, rng)

	start := time.Now()
	resultSingle := searchSingle(cars, priceFrom, priceTo, maxMileage, minYear)
	timeSingle := time.Since(start)

	start = time.Now()
	resultMulti := searchMulti(cars, threadsCount, priceFrom, priceTo, maxMileage, minYear)
	timeMulti := time.Since(start)

	fmt.Println()
	fmt.Printf("Время без потоков: %.3f мс\n", float64(timeSingle.Nanoseconds())/1e6)
	fmt.Printf("Время с потоками (%d): %.3f мс\n", threadsCount, float64(timeMulti.Nanoseconds())/1e6)
	fmt.Printf("Найдено (без потоков): %d\n", len(resultSingle))
	fmt.Printf("Найдено (с потоками): %d\n", len(resultMulti))

	if len(resultSingle) != len(resultMulti) {
		fmt.Println("Предупреждение: количество результатов отличается")
	}

	fmt.Println("\nНайденные автомобили:")
	for _, car := range resultMulti {
		fmt.Printf("%s, %d руб., %d км, %s, %d г.\n",
			car.brand, car.price, car.mileage, car.body, car.year)
	}
}
