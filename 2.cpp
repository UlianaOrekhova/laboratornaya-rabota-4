#include <iostream>
#include <vector>
#include <string>
#include <thread>
#include <chrono>
#include <cstdlib>
#include <ctime>
using namespace std;

struct Car 
{
    string brand, body;
    int price, mileage, year;
};



int main() 
{
    srand(time(0));
    int n, threadsCount, p1, p2, maxMileage, minYear;
    cout << "Размер массива: ";
    if (!(cin >> n)) return 1;
    cout << "Количество потоков: ";
    if (!(cin >> threadsCount)) return 1;
    cout << "Цена от Ц1: ";
    if (!(cin >> p1)) return 1;
    cout << "Цена до Ц2: ";
    if (!(cin >> p2)) return 1;
    cout << "Максимальный пробег П: ";
    if (!(cin >> maxMileage)) return 1;
    cout << "Минимальный год выпуска Г: ";
    if (!(cin >> minYear)) return 1;
    if (n <= 0 || threadsCount <= 0 || p1 > p2 || maxMileage < 0) 
    {
        cout << "Неверные входные данные" << endl;
        return 1;
    }
    string brands[] = {"Toyota", "BMW", "Audi", "Lada", "Kia", "Ford", "Skoda"};
    string bodies[] = {"седан", "хетчбэк", "SUV", "универсал", "купе"};
    vector<Car> cars(n);
    for (auto& c : cars)
        c = {brands[rand() % 7], bodies[rand() % 5], 300000 + rand() % 4700000, rand() % 400000, 1995 + rand() % 32};

    auto fits = [&](const Car& c) {
        return c.price >= p1 && c.price <= p2 && c.mileage <= maxMileage && c.year >= minYear;
    };

    auto s1 = chrono::steady_clock::now();
    vector<Car> r1;
    for (const auto& c : cars)
        if (fits(c)) r1.push_back(c);
    auto e1 = chrono::steady_clock::now();

    auto s2 = chrono::steady_clock::now();
    vector<thread> threads;
    vector<vector<Car>> partial(threadsCount);

    for (int t = 0; t < threadsCount; t++) {
        size_t from = (size_t)n * t / threadsCount;
        size_t to = (size_t)n * (t + 1) / threadsCount; //при нечнтном кол-ве потоков последний просто берет на один больше
														//для 10 машин и 3 потоков будет 1 и 2 потоки по 3 машины а 3 - 4 (from=6 to=10)
        threads.emplace_back([&, t, from, to]() {
            for (size_t i = from; i < to; i++)
                if (fits(cars[i])) partial[t].push_back(cars[i]);
        });
    }
    for (auto& th : threads) th.join();
    vector<Car> r2;
    for (const auto& part : partial)
        r2.insert(r2.end(), part.begin(), part.end());
    auto e2 = chrono::steady_clock::now();

    double t1 = chrono::duration<double, milli>(e1 - s1).count();
    double t2 = chrono::duration<double, milli>(e2 - s2).count();

    cout << endl;
    cout << "Время без потоков: " << t1 << " мс" << endl;
    cout << "Время с потоками (" << threadsCount << "): " << t2 << " мс" << endl;
    cout << "Найдено без потоков: " << r1.size() << endl;
    cout << "Найдено с потоками: " << r2.size() << endl;
    
	cin.ignore();
	cin.get();
    
    cout << endl << "Найденные автомобили:" << endl;
    for (const auto& c : r2)
        cout << c.brand << ", " << c.price << " руб., " << c.mileage << " км, " << c.body << ", " << c.year << " г." << endl;

    return 0;
}
