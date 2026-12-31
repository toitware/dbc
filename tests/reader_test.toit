// Copyright (C) 2026 Toitware ApS. All rights reserved.

import dbc
import expect show *

main:
  test_little_endian
  test_big_endian
  test_float

test_little_endian:
  reader := dbc.Reader #[0x34, 0x12, 0xf0, 0xff]
  expect_equals 0x1234 (reader.read 0 16)
  expect_equals 0x123 (reader.read 4 12)
  expect_equals 0xff (reader.read 20 8)
  expect_equals -1 (reader.read 20 12 --signed)

  // Without '--float' the result is an integer, and can be used as one.
  value/int := reader.read 0 16
  expect_equals 0x34 (value & 0xff)
  expect_equals 0x34 ((reader.read 0 16) & 0xff)

test_big_endian:
  // The values are the ones of the Python package 'cantools'.
  reader := dbc.Reader #[0x12, 0x34, 0x56, 0x78, 0x9a, 0xbc, 0xde, 0xf0]
  expect_equals 0x1234 (reader.read 7 16 --big_endian)
  expect_equals 0x234 (reader.read 3 12 --big_endian)
  expect_equals 0x9a (reader.read 39 8 --big_endian)
  expect_equals -102 (reader.read 39 8 --big_endian --signed)
  expect_equals 0b0101 (reader.read 21 4 --big_endian)
  expect_equals 0x123456789abcdef0 (reader.read 7 64 --big_endian)

test_float:
  bytes := #[0x3f, 0xc0, 0x00, 0x00, 0x00, 0x00, 0xc0, 0x3f]
  reader := dbc.Reader bytes
  expect_equals 1.5 (reader.read 7 32 --big_endian --float)
  expect_equals 1.5 (reader.read 32 32 --float)
