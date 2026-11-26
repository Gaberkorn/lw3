#ifndef HTABLE_H
#define HTABLE_H

#include <string>

class HTable {
private:
    struct HashNode {
        std::string key;
        std::string value;
        HashNode* next;
        explicit HashNode(const std::string& k, const std::string& v) : key(k), value(v), next(nullptr) {}
    };

    HashNode** buckets;
    int capacity;
    int size;

    unsigned int hashFunc(const std::string& key) const;

public:
    explicit HTable(int cap);
    ~HTable();

    void add(const std::string& key, const std::string& value);
    bool get(const std::string& key, std::string& out) const;
    bool del(const std::string& key);
    bool contains(const std::string& key) const;

    bool isEmpty() const;
    int getSize() const;
    void print() const;
    void saveToBinary(const std::string& filename) const;
    void loadFromBinary(const std::string& filename);
    void saveToFile(const std::string& filename) const;
    void loadFromFile(const std::string& filename);
};

#endif