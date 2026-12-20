#include "../FileIO.h"
#include <iostream>

int main()
{
    ArrayADT source, restored;
    source.push("A");
    source.push("B");
    source.push("C");
    try {
        saveObjectFile("demo-cpp.bin", source);
        loadObjectFile("demo-cpp.bin", restored);
        bool same = source.size() == restored.size();
        for (std::size_t i = 0; i < source.size() && same; ++i)
            same = source.get(i) == restored.get(i);
        std::cout << "File: demo-cpp.bin (" << std::filesystem::file_size("demo-cpp.bin")
                  << " bytes)\nRestored:";
        for (std::size_t i = 0; i < restored.size(); ++i)
            std::cout << ' ' << restored.get(i);
        std::cout << "\nRound-trip successful: " << std::boolalpha << same << '\n';
        return same ? 0 : 1;
    } catch (const std::exception& e) {
        std::cerr << e.what() << '\n';
        return 1;
    }
}
