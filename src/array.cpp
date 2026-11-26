#include "array.h"
#include <iostream>
#include <fstream>
#include <sstream>

using namespace std;

Array::Array()
{
    capacity = 4;
    size = 0;
    data = new string[capacity];
}

Array::~Array()
{
    delete[] data;
}

void Array::increaseSize()
{
    size_t new_capacity = capacity * 2;
    string *new_data = new string[new_capacity];
    for (size_t i = 0; i < size; i++)
    {
        new_data[i] = data[i];
    }
    delete[] data;
    data = new_data;
    capacity = new_capacity;
}

void Array::push(const string &value)
{
    if (size == capacity)
        increaseSize();
    data[size] = value;
    size++;
}

void Array::pushAt(const string &value, size_t index)
{
    if (index < 0 || index > size)
        throw runtime_error("Index out of bounds");

    if (size == capacity)
        increaseSize();

    for (size_t i = size; i > index; i--)
        data[i] = data[i - 1];

    data[index] = value;
    size++;
}

bool Array::get(size_t index, string &out) const
{
    if (index < 0 || index >= size)
        return false;
    out = data[index];
    return true;
}

void Array::set(size_t index, const string &value)
{
    if (index < 0 || index >= size)
        throw runtime_error("Index out of bounds");
    data[index] = value;
}

bool Array::del(size_t index, string &out)
{
    if (index < 0 || index >= size)
        return false;
    out = data[index];

    for (size_t i = index; i < size - 1; i++)
        data[i] = data[i + 1];
    data[size - 1].clear();
    size--;
    return true;
}

void Array::saveToBinary(const string &filename) const
{
    ofstream file(filename, ios::binary);
    if (!file.is_open())
        throw runtime_error("Failed to open file");

    file.write(reinterpret_cast<const char *>(&size), sizeof(size));
    file.write(reinterpret_cast<const char *>(&capacity), sizeof(capacity));

    for (size_t i = 0; i < size; i++)
    {
        size_t len = data[i].length();
        file.write(reinterpret_cast<const char *>(&len), sizeof(len));
        file.write(data[i].c_str(), len);
    }
    file.close();
}

void Array::loadFromBinary(const string &filename)
{
    ifstream file(filename, ios::binary);
    if (!file.is_open())
        throw runtime_error("Failed to open file");

    delete[] data;
    size = 0;

    file.read(reinterpret_cast<char *>(&size), sizeof(size));
    file.read(reinterpret_cast<char *>(&capacity), sizeof(capacity));

    data = new string[capacity];

    for (size_t i = 0; i < size; i++)
    {
        size_t len;
        file.read(reinterpret_cast<char *>(&len), sizeof(len));

        string s(len, '\0');
        file.read(&s[0], len);
        data[i] = s;
    }
    file.close();
}

void Array::saveToFile(const string &filename) const
{
    ofstream file(filename);
    if (!file.is_open())

        throw runtime_error("Failed to open file");

    for (size_t i = 0; i < size; i++)
    {
        file << data[i] << " ";
    }

    if (size < capacity)
    {
        for (size_t i = 0; i < (capacity - size); i++)
        {
            file << "# ";
        }
    }
}

void Array::loadFromFile(const string &filename)
{
    ifstream file(filename);
    if (!file.is_open())
        throw runtime_error("Failed to open file");

    string line;
    if (std::getline(file, line))
    {
        stringstream ss(line);
        string inputData;
        string emptySlot = {'#'};

        while (ss >> inputData)
        {
            if (inputData == emptySlot)
                break;

            push(inputData);
        }
    }
}

    bool Array::isEmpty() const { return size == 0; }
    size_t Array::getSize() const { return size; }
    size_t Array::getCapacity() const { return capacity; }