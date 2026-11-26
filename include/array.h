#ifndef ARRAY_H
#define ARRAY_H

#include <string>

class Array{
private:
    std::string* data;
    size_t size;
    size_t capacity;

    void increaseSize();

public:
    Array();
    ~Array();

    void push(const std::string& value);
    void pushAt(const std::string& value, size_t index);
    bool get(size_t index, std::string& out) const;
    void set(size_t index, const std::string& value);
    bool del(size_t index, std::string& out);

    bool isEmpty() const;
    size_t getSize() const;
    size_t getCapacity() const;
    void saveToBinary(const std::string& filename) const;
    void loadFromBinary(const std::string& filename);
    void saveToFile(const std::string& filename) const;
    void loadFromFile(const std::string& filename);
};
#endif