#include "Serialization.h"
#include <iostream>
#include <cstdint>
#include <stdexcept>
namespace {
constexpr uint32_t limit = 1000000;
void writeSize(std::ostream& out, std::size_t n) {
    if (n > limit) throw std::runtime_error("size limit");
    for (unsigned i=0;i<4;++i) out.put(static_cast<char>((n>>(8*i))&255));
}
uint32_t readSize(std::istream& in) {
    uint32_t n=0;
    for(unsigned i=0;i<4;++i) {
        int c=in.get();
        if(c==EOF) throw std::runtime_error("truncated header");
        n |= static_cast<uint32_t>(c)<<(8*i);
    }
    if(n>limit) throw std::runtime_error("size limit");
    return n;
}
}
void saveBinary(std::ostream& out,const std::vector<std::string>& values) {
    writeSize(out,values.size());
    for(const auto& v:values) {writeSize(out,v.size());out.write(v.data(),v.size());}
    if(!out) throw std::runtime_error("write failed");
}
std::vector<std::string> loadBinary(std::istream& in) {
    std::vector<std::string> result;
    auto n=readSize(in);
    for(uint32_t i=0;i<n;++i) {
        std::string v(readSize(in),'\0');
        if(!in.read(v.data(),v.size())) throw std::runtime_error("truncated value");
        result.push_back(std::move(v));
    }
    return result;
}
