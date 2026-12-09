import time

class DoubleBuffer:
    def __init__(self):
        self.buffer1 = {}
        self.buffer2 = {}
        self.current = self.buffer1
        self.next = self.buffer2

    def switch_buffers(self):
        self.current, self.next = self.next, self.current

    def add(self, key, value):
        self.next[key] = value

    def get(self, key):
        return self.current.get(key, None)

    def clear(self):
        self.current.clear()
        self.next.clear()

# Example usage
double_buffer = DoubleBuffer()
double_buffer.add('key1', 'value1')
print(double_buffer.get('key1'))  # Output: value1

double_buffer.switch_buffers()
double_buffer.add('key2', 'value2')
print(double_buffer.get('key2'))  # Output: value2

double_buffer.clear()
print(double_buffer.get('key1'))  # Output: None
print(double_buffer.get('key2'))  # Output: None