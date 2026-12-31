// Copyright (C) 2021 Toitware ApS. All rights reserved.

/**
Bit-based Reader for reading integer values at arbritary offsets and widths, within
  a byte array.
*/
class Reader:
  data_/ByteArray

  constructor .data_:

  /**
  Reads the value with $bit_size bits at the given $bit_offset.

  The bits of each byte are counted from the least significant one.
  If $big_endian is false, then $bit_offset is the position of the least significant
    bit of the value. Otherwise it is the position of the most significant bit.
    This is the same as in DBC files.

  If $float is true, returns the 32 or 64 bits as a floating-point number. Otherwise
    returns an integer.
  */
  read bit_offset/int bit_size/int --signed=false --big_endian/bool=false --float/bool=false:
    bits := big_endian
        ? read_bits_big_endian_ bit_offset bit_size
        : read_bits_ bit_offset bit_size
    if float: return bit_size == 32 ? (float32_ bits) : (float64_ bits)
    if signed: bits = (bits << (64 - bit_size)) >> (64 - bit_size)
    return bits

  read_bits_ bit_offset/int bit_size/int:
    offset_in_byte := bit_offset & 0b111
    result := 0
    result_width := 0
    while bit_size > 0:
      byte := data_[bit_offset >> 3]
      byte_width := 8 - offset_in_byte
      value := ?
      value_width := ?
      if (offset_in_byte + bit_size) >= 8:
        // Read rest of byte.
        value = byte >> offset_in_byte
        value_width = byte_width
      else:
        // Read part of byte.
        byte_shifted := byte >> offset_in_byte
        value = byte_shifted & ~(0xff << bit_size)
        value_width = bit_size

      result |= value << result_width
      result_width += value_width

      bit_size -= byte_width
      bit_offset += byte_width
      offset_in_byte = 0

    return result

  read_bits_big_endian_ bit_offset/int bit_size/int -> int:
    byte_offset := bit_offset >> 3
    available := (bit_offset & 0b111) + 1
    result := 0
    while bit_size > 0:
      width := min available bit_size
      value := data_[byte_offset++] >> (available - width)
      result = (result << width) | (value & ((1 << width) - 1))
      bit_size -= width
      available = 8
    return result

  // The parameter 'float' of $read shadows the class.
  static float32_ bits/int -> float: return float.from_bits32 bits
  static float64_ bits/int -> float: return float.from_bits bits

/**
Converts the raw value to the physical values, as describes by the parameters.
*/
to_physical raw/num factor/num offset/num min_value/num max_value/num -> num:
  value := raw * factor + offset
  if min_value == max_value: return value
  return min max_value (max min_value value)


reverse_bits num/int:
  print num
  rev := 0

  bits := 4

  for i := 0; i < bits; i++:
    rev = (rev << 1) | (num & 0x01);
    num >>= 1

  print rev
  return rev
