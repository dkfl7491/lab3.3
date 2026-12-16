#pragma once
#include <string>
#include <vector>
#include <iosfwd>
// Формат: число строк и длины строк (uint32 little endian), затем байты.
void saveBinary(std::ostream& out, const std::vector<std::string>& values);
std::vector<std::string> loadBinary(std::istream& in);
