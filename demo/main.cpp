#include "ObjectIO.h"
#include <iostream>
#include <fstream>
#include <stdexcept>

using namespace std;

template <typename T>
void printValues(const T& values)
{
    cout << "[ ";
    for (const auto& value : values)
        cout << value << " ";
    cout << "]\n";
}

int main()
{
    cout << boolalpha;
    cout << "=== C++ CONTROL EXAMPLE ===\n";

    cout << "\n1. ARRAY\n";
    ArrayADT a;
    a.push("A");
    a.push("C");
    a.insert(1, "B");

    cout << "After insertion: ";
    printValues(vector<string>(a.values(), a.values() + a.size()));

    cout << "Get(1): " << a.get(1) << '\n';
    a.remove(1);

    cout << "After removal: ";
    printValues(vector<string>(a.values(), a.values() + a.size()));

    cout << "\n2. SINGLY LINKED LIST\n";
    SinglyList sl;
    sl.pushBack("B");
    sl.pushFront("A");
    sl.pushBack("C");

    cout << "Initial list: ";
    printValues(sl.values());
    sl.removeValue("B");
    cout << "After removing B: ";
    printValues(sl.values());

    cout << "\n3. DOUBLY LINKED LIST\n";
    DoublyList dl;
    dl.pushBack("A");
    dl.pushBack("C");
    dl.insertBefore("C", "B");

    cout << "After insertion: ";
    printValues(dl.values());
    dl.removeBack();
    cout << "After removing last element: ";
    printValues(dl.values());

    cout << "\n4. QUEUE (FIFO)\n";
    QueueADT q;
    q.push("A");
    q.push("B");
    q.push("C");

    cout << "Initial queue: ";
    printValues(q.values());
    cout << "Pop: " << q.pop() << '\n';
    cout << "Front: " << q.get() << '\n';

    cout << "\n5. STACK (LIFO)\n";
    StackADT s;
    s.push("A");
    s.push("B");
    s.push("C");

    cout << "Pushed: A B C\n";
    cout << "Pop: " << s.pop() << '\n';
    cout << "Top: " << s.get() << '\n';

    cout << "\n6. HASH SET\n";
    HashSet hs;
    hs.add("A");
    hs.add("B");

    cout << "Duplicate A added: " << hs.add("A") << '\n';
    cout << "Contains B: " << hs.has("B") << '\n';
    hs.remove("B");
    cout << "After removing B: ";
    printValues(hs.values());

    cout << "\n7. OPEN ADDRESSING\n";
    for (bool mode : {false, true})
    {
        OpenTable<int> table(mode);

        cout << (mode ? "Double hashing" : "Linear probing") << '\n';

        table.put("Alice", 10);
        table.put("Bob", 20);
        table.put("Alice", 30);

        if (auto* value = table.find("Alice"))
            cout << "Alice: " << *value << '\n';

        table.erase("Bob");
        cout << "Contains Bob: " << table.contains("Bob") << '\n';
    }

    cout << "\n8. FULL BINARY TREE\n";
    FullBinaryTree tree;
    tree.insert("A");
    tree.insert("B");
    tree.insert("C");

    cout << "Inserted: ";
    printValues(tree.insertionValues());
    cout << "Is full: " << tree.isFull() << '\n';
    cout << "Contains B: " << tree.contains("B") << '\n';
    cout << "Contains X: " << tree.contains("X") << '\n';

    cout << "\n9. BINARY SERIALIZATION\n";

    {
        ofstream out("demo-cpp.bin", ios::binary);
        saveObject(out, a);

        if (!out)
            throw runtime_error("Write failed");
    }

    ArrayADT restored;

    {
        ifstream in("demo-cpp.bin", ios::binary);
        if (!in)
            throw runtime_error("Read failed");

        loadObject(in, restored);
    }

    vector<string> original(a.values(), a.values() + a.size());
    vector<string> loaded(
        restored.values(),
        restored.values() + restored.size()
    );

    cout << "Original: ";
    printValues(original);
    cout << "Restored: ";
    printValues(loaded);
    cout << "Round-trip successful: " << (original == loaded) << '\n';

    return 0;
}

