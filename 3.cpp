#include <iostream>
#include <vector>
#include <thread>
#include <mutex>
#include <chrono>
#include <string>

using namespace std;

const int N = 5;
const int MEALS = 3;

mutex forks[N];
mutex coutMutex;
int eaten[N] = {0};

void print(int id, const string& text) 
{
lock_guard<mutex> lock(coutMutex);
cout << "Философ " << id + 1 << " " << text << endl;
}

void pause(int id, int meal) {
int ms = 100 + (id * 41 + meal * 67) % 200;
this_thread::sleep_for(chrono::milliseconds(ms));
}

void philosopher(int id) 
{
    int left = id;
    int right = (id + 1) % N;
int first;
int second;

if (left < right) {
    first = left;
    second = right;
} else {
    first = right;
    second = left;
}

    for (int i = 0; i < MEALS; i++) 
    {
    print(id, "размышляет");
    pause(id, i);

    print(id, "проголодался");
    forks[first].lock();
    print(id, "взял вилку " + to_string(first + 1));
    forks[second].lock();
        print(id, "взял вилку " + to_string(second + 1));

    print(id, "ест (раз: " + to_string(i + 1) + ")");
        pause(id, i + 1);
    eaten[id]++;

        forks[second].unlock();
     forks[first].unlock();
        print(id, "положил вилки");
    }

    print(id, "наелся и ушел");
}

int main() {
vector<thread> threads;
 for (int i = 0; i < N; i++)
    threads.push_back(thread(philosopher, i));

for (int i = 0; i < N; i++)
    threads[i].join();

cout << endl << "Итог:" << endl;
for (int i = 0; i < N; i++)
    cout << "Философ " << i + 1 << " поел " << eaten[i] << " раз" << endl;

return 0;
}
