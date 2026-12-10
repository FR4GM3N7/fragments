#include <iostream>
#include <vector>
#include <chrono>
#include <thread>

class TimedCycleBuffer {
public:
    TimedCycleBuffer(size_t capacity, std::chrono::milliseconds timeout)
        : capacity_(capacity), timeout_(timeout), last_access_(std::chrono::steady_clock::now()) {}

    void add(int value) {
        if (buffer_.size() >= capacity_) {
            buffer_.erase(buffer_.begin());
        }
        buffer_.push_back(value);
        last_access_ = std::chrono::steady_clock::now();
    }

    void cleanup() {
        auto now = std::chrono::steady_clock::now();
        if (now - last_access_ > timeout_) {
            buffer_.clear();
            last_access_ = now;
        }
    }

    void print() const {
        for (int value : buffer_) {
            std::cout << value << " ";
        }
        std::cout << std::endl;
    }

private:
    size_t capacity_;
    std::chrono::milliseconds timeout_;
    std::vector<int> buffer_;
    std::chrono::time_point<std::chrono::steady_clock> last_access_;
};

int main() {
    TimedCycleBuffer buffer(3, std::chrono::seconds(1));
    buffer.add(1);
    std::this_thread::sleep_for(std::chrono::seconds(2));
    buffer.cleanup();
    buffer.print();
    return 0;
}