#pragma once

#include "ObjectIO.h"
#include <filesystem>
#include <fstream>
#include <stdexcept>

// Бинарная запись состояния объекта в файл.
template<class T>
void saveObjectFile(const std::filesystem::path& path, const T& object)
{
    std::ofstream out(path, std::ios::binary | std::ios::trunc);
    if (!out)
        throw std::runtime_error("cannot open file for writing");
    saveObject(out, object);
    out.close();
    if (!out)
        throw std::runtime_error("cannot close output file");
}

// Восстановление в новый пустой объект. Поток закрывается автоматически.
template<class T>
void loadObjectFile(const std::filesystem::path& path, T& object)
{
    std::ifstream in(path, std::ios::binary);
    if (!in)
        throw std::runtime_error("cannot open file for reading");
    loadObject(in, object);
}
