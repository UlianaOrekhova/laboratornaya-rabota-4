#pragma once
#include <atomic>
#include <barrier>
#include <condition_variable>
#include <mutex>
#include <random>
#include <string>
#include <thread>
#include <vector>
#include <semaphore.h>

class MutexLock {
    std::mutex m;
public:
    void lock() {m.lock();}
    void unlock() {m.unlock();}
};

class SemaphoreLock {
    sem_t s;
public:
    SemaphoreLock() {sem_init(&s, 0, 1);}
    ~SemaphoreLock() {sem_destroy(&s);}
    void lock() {sem_wait(&s);}
    void unlock() {sem_post(&s);}
};

class SpinLock {
    std::atomic_flag flag = ATOMIC_FLAG_INIT;
public:
    void lock() {
        while (flag.test_and_set(std::memory_order_acquire)) {
        }
    }
    void unlock() {flag.clear(std::memory_order_release);}
};

class SpinWaitLock {
    std::atomic_flag flag = ATOMIC_FLAG_INIT;
public:
    void lock() {
        int count = 0;
        while (flag.test_and_set(std::memory_order_acquire)) {
            if (++count > 10) {
                std::this_thread::yield();
            }
        }
    }
    void unlock() { flag.clear(std::memory_order_release); }
};

class Monitor {
    std::mutex m;
    std::condition_variable cv;
    bool busy = false;
public:
    void lock() {
        std::unique_lock<std::mutex> ul(m);
        cv.wait(ul, [this] { return !busy; });
        busy = true;
    }
    void unlock() {
        {
            std::lock_guard<std::mutex> lg(m);
            busy = false;
        }
        cv.notify_one();
    }
};

struct Result {
    std::string track;
    std::vector<int> order;
};

inline char randomChar(std::mt19937& gen) {
    std::uniform_int_distribution<int> dist(33, 126);
    return static_cast<char>(dist(gen));
}

template <class Lock>
Result raceWithLock(int threads, int count) {
    Lock lock;
    Result res;
    std::barrier start(threads);
    std::vector<std::thread> pool;

    for (int id = 0; id < threads; id++) {
        pool.emplace_back([&, id] {
            std::mt19937 gen(std::random_device{}());
            start.arrive_and_wait();
            for (int i = 0; i < count; i++) {
                char c = randomChar(gen);
                std::lock_guard<Lock> guard(lock);
                res.track += c;
            }
            std::lock_guard<Lock> guard(lock);
            res.order.push_back(id + 1);
        });
    }

    for (auto& t : pool) {
        t.join();
    }
    return res;
}

inline Result raceWithBarrier(int threads, int count) {
    Result res;
    res.track.resize(static_cast<size_t>(threads) * count);
    std::barrier step(threads);
    std::mutex m;
    std::vector<std::thread> pool;

    for (int id = 0; id < threads; id++) {
        pool.emplace_back([&, id] {
            std::mt19937 gen(std::random_device{}());
            for (int i = 0; i < count; i++) {
                step.arrive_and_wait();
                res.track[static_cast<size_t>(i) * threads + id] = randomChar(gen);
            }
            std::lock_guard<std::mutex> guard(m);
            res.order.push_back(id + 1);
        });
    }

    for (auto& t : pool) {
        t.join();
    }
    return res;
}

struct Primitive {
    const char* name;
    Result (*run)(int, int);
};

inline const Primitive primitives[] = {
    {"Mutex", raceWithLock<MutexLock>},
    {"Semaphore", raceWithLock<SemaphoreLock>},
    {"Barrier", raceWithBarrier},
    {"SpinLock", raceWithLock<SpinLock>},
    {"SpinWait", raceWithLock<SpinWaitLock>},
    {"Monitor", raceWithLock<Monitor>},
};
