#include <chrono>
#include <cstdio>
#include <iostream>
#include "race.h"

int main() {
    int threads, count;
    std::cout << "Количество потоков: ";
    std::cin >> threads;
    std::cout << "Символов на поток: ";
    std::cin >> count;

    if (!std::cin || threads < 1 || threads > 1000 || count < 1 || count > 1000000) {
        std::cout << "Ошибка ввода\n";
        return 1;
    }

    for (const auto& p : primitives) {
        auto begin = std::chrono::steady_clock::now();
        Result res = p.run(threads, count);
        auto end = std::chrono::steady_clock::now();
        double ms = std::chrono::duration<double, std::milli>(end - begin).count();

        std::cout << "\n" << p.name << "\n";
        std::cout << "Трасса: " << res.track.substr(0, 60) << "\n";
        std::cout << "Порядок финиша:";
        for (int id : res.order) {
            std::cout << " " << id;
        }
        std::cout << "\nВсего символов: " << res.track.size() << "\n";
        std::printf("Время: %.3f мс\n", ms);
        std::fflush(stdout);
    }
}
