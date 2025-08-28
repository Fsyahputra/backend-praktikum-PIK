import request from "supertest";
import { describe, it, expect } from "bun:test";
import { StatusCodes } from "http-status-codes";

const host: string = "http://localhost:8080";

type NewMhs = {
  nama: string;
  nim: string;
  password: string;
};

type Soal = {
  praktikumId: string;
  judulSoal: string;
  input: object;
  expectedOutput: object;
  deskripsiSoal: string;
};

type Praktikum = {
  judul_praktikum: string;
  deskripsi: string;
  tanggal_praktikum: string; // ISO 8601 date string e.g. "2023-10-01"
};

type ValidateAnswerHandlerPayload = {
  answer: boolean;
  soalId: string;
};

type LoginPayload = {
  nim: string;
  password: string;
};

type ResetPasswordPayload = {
  nim: string;
  new_password: string;
};

describe("AccountMgmt", () => {
  function registerMahasiswa(newMhs: NewMhs) {
    return request(host).post("/mahasiswa").send(newMhs).set("Content-Type", "application/json");
  }

  function loginMahasiswa(loginData: { nim: string; password: string }) {
    return request(host).post("/mahasiswa/login").send(loginData).set("Content-Type", "application/json");
  }

  async function RegisterMahasiswaHappyPath(newMhs: NewMhs) {
    const registerResponse = await registerMahasiswa(newMhs);
    expect(registerResponse.status).toBe(StatusCodes.CREATED);
    expect(registerResponse.body).toHaveProperty("data");
    expect(registerResponse.body.data).toHaveProperty("mahasiswaId");
    return registerResponse;
  }

  async function RegisterMahasiswaConflictPath(newMhs: NewMhs) {
    const registerResponse = await registerMahasiswa(newMhs);
    expect(registerResponse.status).toBe(StatusCodes.CONFLICT);
    expect(registerResponse.body).toHaveProperty("status");
    expect(registerResponse.body).toHaveProperty("message");
    expect(registerResponse.body.status).toBe("error");
    expect(registerResponse.body.message).toBeDefined();
    return registerResponse;
  }

  describe("Register Mahasiswa", () => {
    it("should Response with bad request when no body is sent", async () => {
      const response = await request(host).post("/mahasiswa");
      expect(response.status).toBe(StatusCodes.BAD_REQUEST);
    });

    it("should Response with bad request when empty body is sent", async () => {
      const response = await request(host).post("/mahasiswa").send({}).set("Content-Type", "application/json");
      expect(response.status).toBe(StatusCodes.BAD_REQUEST);
    });

    it("should Response with bad request when invalid body is sent", async () => {
      const response = await request(host).post("/mahasiswa").send({ nama: "Muhammad Fadhil" }).set("Content-Type", "application/json");
      expect(response.status).toBe(StatusCodes.BAD_REQUEST);
    });

    it("should Response with created when valid body is sent", async () => {
      const newMhs = {
        nama: "Muhammad Fadhil",
        nim: "221104210002",
        password: "password123",
      };
      const response = await request(host).post("/mahasiswa").send(newMhs).set("Content-Type", "application/json");
      expect(response.status).toBe(StatusCodes.CREATED);
    });

    it("should response with conflict when duplicate nim is sent", async () => {
      const newMhs = {
        nama: "Muhammad Aghil Surya Syahputra",
        nim: "221104210003",
        password: "password123",
      };
      await RegisterMahasiswaHappyPath(newMhs);
      await RegisterMahasiswaConflictPath(newMhs);
    });
  });

  describe("Login Mahasiswa", () => {
    const loginEndpoint = "/mahasiswa/login";
    it("Should response with bad request when no body is sent", async () => {
      const response = await request(host).post(loginEndpoint);
      expect(response.status).toBe(StatusCodes.BAD_REQUEST);
    });

    it("Should response with bad request when empty body is sent", async () => {
      const response = await request(host).post(loginEndpoint).send({}).set("Content-Type", "application/json");
      expect(response.status).toBe(StatusCodes.BAD_REQUEST);
    });

    it("Should response with bad request when invalid body is sent", async () => {
      const response = await request(host).post(loginEndpoint).send({ nim: "221104210002" }).set("Content-Type", "application/json");
      expect(response.status).toBe(StatusCodes.BAD_REQUEST);
      const response2 = await request(host).post(loginEndpoint).send({ password: "password123" }).set("Content-Type", "application/json");
      expect(response2.status).toBe(StatusCodes.BAD_REQUEST);
    });

    it("Should response with unauthorized when invalid nim is sent", async () => {
      const loginData = {
        nim: "000000000000",
        password: "password123",
      };
      const response = await request(host).post(loginEndpoint).send(loginData).set("Content-Type", "application/json");
      expect(response.status).toBe(StatusCodes.UNAUTHORIZED);
    });

    it("Should response with status ok when valid nim and password is sent", async () => {
      const newMhs = {
        nama: "Mahasiswa Baru",
        nim: "22110421001",
        password: "password123",
      };

      const _ = await registerMahasiswa(newMhs);
      const loginData = {
        nim: newMhs.nim,
        password: newMhs.password,
      };
      const loginResponse = await request(host).post(loginEndpoint).send(loginData).set("Content-Type", "application/json");
      expect(loginResponse.status).toBe(StatusCodes.OK);
      expect(loginResponse.body).toHaveProperty("data");
      expect(loginResponse.body.data).toHaveProperty("token");
      expect(loginResponse.body.data.token).toBeTruthy();
    });
  });

  describe("Reset Mahasiswa Password", () => {
    const resetEndpoint: string = "/mahasiswa/ResetPassword";
    it("Should response with bad Request if body is not valid", async () => {
      const response = await request(host).post(resetEndpoint).send({}).set("Content-Type", "application/json");
      expect(response.status).toBe(StatusCodes.BAD_REQUEST);
    });

    it("Should response with not found if nim is not registered", async () => {
      const resetPasswordPayload: ResetPasswordPayload = {
        nim: "000000000000",
        new_password: "newPassword123",
      };
      const response = await request(host).post(resetEndpoint).send(resetPasswordPayload).set("Content-Type", "application/json");
      expect(response.status).toBe(StatusCodes.NOT_FOUND);
      expect(response.body).toHaveProperty("status");
      expect(response.body).toHaveProperty("message");
      expect(response.body.status).toBe("error");
      expect(response.body.message).toBeDefined();
    });

    it("Should response with ok if nim is registered", async () => {
      const newMhs = {
        nama: "Mahasiswa Baru Reset Password",
        nim: "221104210041",
        password: "oldPassword123",
      };

      const _ = await RegisterMahasiswaHappyPath(newMhs);

      const resetPasswordPayload: ResetPasswordPayload = {
        nim: newMhs.nim,
        new_password: "newPassword123",
      };
      const response = await request(host).post(resetEndpoint).send(resetPasswordPayload).set("Content-Type", "application/json");
      expect(response.status).toBe(StatusCodes.OK);
      expect(response.body).toHaveProperty("status");
      expect(response.body.status).toBe("success");
      expect(response.body.data).toHaveProperty("mahasiswaId");

      const loginData = {
        nim: newMhs.nim,
        password: resetPasswordPayload.new_password,
      };
      const loginResponse = await loginMahasiswa(loginData);
      expect(loginResponse.status).toBe(StatusCodes.OK);
      expect(loginResponse.body).toHaveProperty("data");
      expect(loginResponse.body.data).toHaveProperty("token");
      expect(loginResponse.body.data.token).toBeTruthy();
    });
  });

  describe("Auth Middleware", () => {
    const testAuthEndpoint: string = "/mahasiswa/TestAuth";
    it("Should response with unauthorized if no token is provided", async () => {
      const response = await request(host).get(testAuthEndpoint);
      expect(response.status).toBe(StatusCodes.UNAUTHORIZED);
      expect(response.body).toHaveProperty("status");
      expect(response.body).toHaveProperty("message");
      expect(response.body.status).toBe("error");
      expect(response.body.message).toBeDefined();
    });

    it("Should response with unauthorized if invalid token is provided", async () => {
      const response = await request(host).get(testAuthEndpoint).set("Authorization", "Bearer invalid_token");
      expect(response.status).toBe(StatusCodes.UNAUTHORIZED);
      expect(response.body).toHaveProperty("status");
      expect(response.body).toHaveProperty("message");
      expect(response.body.status).toBe("error");
      expect(response.body.message).toBeDefined();
    });

    it("Should response with ok if valid token is provided", async () => {
      const newMhs = {
        nama: "Mahasiswa Auth test",
        nim: "22110142100010",
        password: "password123",
      };

      const _ = await registerMahasiswa(newMhs);
      const loginData = {
        nim: newMhs.nim,
        password: newMhs.password,
      };

      const loginResponse = await loginMahasiswa(loginData);
      expect(loginResponse.status).toBe(StatusCodes.OK);
      expect(loginResponse.body).toHaveProperty("data");
      expect(loginResponse.body.data).toHaveProperty("token");
      expect(loginResponse.body.data.token).toBeTruthy();

      const token = loginResponse.body.data.token;
      const authResponse = await request(host).get(testAuthEndpoint).set("Authorization", `Bearer ${token}`);
      expect(authResponse.status).toBe(StatusCodes.OK);
      expect(authResponse.body).toHaveProperty("status");
      expect(authResponse.body.status).toBe("success");
      expect(authResponse.body).toHaveProperty("data");
      expect(authResponse.body.data.NIM).toBe(newMhs.nim);
    });
  });
});

describe("PracticeMgmt", () => {
  const practiceEndpoint: string = "/praktikum/";
  it("should response with status created when valid body is sent", async () => {
    const newPractice = {
      judul_praktikum: "Praktikum Basis Data",
      deskripsi: "Praktikum tentang basis data",
      tanggal_praktikum: "2023-10-01",
    };
    const response = await request(host).post(practiceEndpoint).send(newPractice).set("Content-Type", "application/json");
    expect(response.status).toBe(StatusCodes.CREATED);
    expect(response.body).toHaveProperty("data");
    expect(response.body.data).toHaveProperty("praktikumId");
  });

  it("should response with status bad request when invalid body is sent", async () => {
    const newPractice = {
      judul_praktikum: "Praktikum Basis Data",
      // deskripsi is missing
      tanggal_praktikum: "2023-10-01",
    };
    const response = await request(host).post(practiceEndpoint).send(newPractice).set("Content-Type", "application/json");
    expect(response.status).toBe(StatusCodes.BAD_REQUEST);
  });

  it("Should response with status bad request when no body is sent", async () => {
    const response = await request(host).post(practiceEndpoint);
    expect(response.status).toBe(StatusCodes.BAD_REQUEST);
  });

  it("Should response with status bad request when body is null", async () => {
    const response = await request(host).post(practiceEndpoint).send({});
    expect(response.status).toBe(StatusCodes.BAD_REQUEST);
  });
});

describe("SoalMgmt", () => {
  const SoalMgmtEndPoint: string = "/soal";

  describe("RegisterSoal", () => {
    it("Should response with status bad request when body is null", async () => {
      const response = await request(host).post(SoalMgmtEndPoint).send({}).set("Content-Type", "application/json");
      expect(response.status).toBe(StatusCodes.BAD_REQUEST);
    });

    it("Should response with status bad request when no body is sent", async () => {
      const response = await request(host).post(SoalMgmtEndPoint);
      expect(response.status).toBe(StatusCodes.BAD_REQUEST);
    });

    it("Should response with status bad request when invalid body is sent", async () => {
      const newSoal = {
        deskripsiSoal: "Soal tentang algoritma",
        tanggal_dibuat: "2023-10-01",
      };
      const response = await request(host).post(SoalMgmtEndPoint).send(newSoal).set("Content-Type", "application/json");
      expect(response.status).toBe(StatusCodes.BAD_REQUEST);
    });

    it("Should response with bad request when missing fields in body", async () => {
      const newSoal = {};
      const response = await request(host).post(SoalMgmtEndPoint).send(newSoal).set("Content-Type", "application/json");
      expect(response.status).toBe(StatusCodes.BAD_REQUEST);
    });

    it("Should response with status created when valid body is sent", async () => {
      const newPractice = {
        judul_praktikum: "Praktikum Basis Data",
        deskripsi: "Praktikum tentang basis data",
        tanggal_praktikum: "2023-10-01",
      };

      const practiceResponse = await request(host).post("/praktikum/").send(newPractice).set("Content-Type", "application/json");
      expect(practiceResponse.status).toBe(StatusCodes.CREATED);
      expect(practiceResponse.body).toHaveProperty("data");
      expect(practiceResponse.body.data).toHaveProperty("praktikumId");
      const praktikumId = practiceResponse.body.data.praktikumId;
      const jsonInput = {
        input: [
          {
            nama: "angka",
            tipe: "number",
          },
          {
            nama: "teks",
            tipe: "string",
          },
        ],
      };

      const expectedOutput = {
        output: [
          {
            nama: "hasilAngka",
            tipe: "number",
          },
          {
            nama: "hasilTeks",
            tipe: "string",
          },
        ],
      };

      const newSoal = {
        judulSoal: "Soal Algoritma",
        praktikumId: praktikumId,
        deskripsiSoal: "Soal tentang algoritma",
        input: jsonInput,
        expectedOutput: expectedOutput,
      };

      const response = await request(host).post(SoalMgmtEndPoint).send(newSoal).set("Content-Type", "application/json");
      expect(response.status).toBe(StatusCodes.CREATED);
      expect(response.body).toHaveProperty("data");
      expect(response.body.data).toHaveProperty("soalId");
    });

    it("Should response with status bad request when input and expectedOutput are not valid JSON strings", async () => {
      const newPractice = {
        judul_praktikum: "Praktikum Basis Data",
        deskripsi: "Praktikum tentang basis data",
        tanggal_praktikum: "2023-10-01",
      };

      const practiceResponse = await request(host).post("/praktikum/").send(newPractice).set("Content-Type", "application/json");
      expect(practiceResponse.status).toBe(StatusCodes.CREATED);
      expect(practiceResponse.body).toHaveProperty("data");
      expect(practiceResponse.body.data).toHaveProperty("praktikumId");
      const praktikumId = practiceResponse.body.data.praktikumId;

      const newSoal = {
        judulSoal: "Soal Algoritma",
        praktikumId: praktikumId,
        deskripsiSoal: "Soal tentang algoritma",
        input: "invalid json string",
        expectedOutput: "another invalid json string",
      };

      const response = await request(host).post(SoalMgmtEndPoint).send(newSoal).set("Content-Type", "application/json");
      expect(response.status).toBe(StatusCodes.BAD_REQUEST);
    });

    it("Should response with status not found when praktikumId is not found", async () => {
      const jsonInput = {
        input: [
          {
            nama: "angka",
            tipe: "number",
          },
          {
            nama: "teks",
            tipe: "string",
          },
        ],
      };

      const expectedOutput = {
        output: [
          {
            nama: "hasilAngka",
            tipe: "number",
          },
          {
            nama: "hasilTeks",
            tipe: "string",
          },
        ],
      };

      const newSoal = {
        judulSoal: "Soal Algoritma",
        praktikumId: "99999",
        deskripsiSoal: "Soal tentang algoritma",
        input: jsonInput,
        expectedOutput: expectedOutput,
      };

      const response = await request(host).post(SoalMgmtEndPoint).send(newSoal).set("Content-Type", "application/json");
      expect(response.status).toBe(StatusCodes.NOT_FOUND);
      expect(response.body).toHaveProperty("status");
      expect(response.body).toHaveProperty("message");
      expect(response.body.status).toBe("error");
      expect(response.body.message).toBeDefined();
    });
  });

  describe("GetSoalById", () => {
    it("Should response with status not found when soalId is not found", async () => {
      const response = await request(host).get(`${SoalMgmtEndPoint}/99999`);
      expect(response.status).toBe(StatusCodes.NOT_FOUND);
      expect(response.body).toHaveProperty("status");
      expect(response.body).toHaveProperty("message");
      expect(response.body.status).toBe("error");
      expect(response.body.message).toBeDefined();
    });
    it("Should response with status ok when soalId is found", async () => {
      const newPractice = {
        judul_praktikum: "Praktikum variabel",
        deskripsi: "Praktikum tentang variabel",
        tanggal_praktikum: "2023-10-01",
      };

      const registerPracticeResponse = await request(host).post("/praktikum/").send(newPractice).set("Content-Type", "application/json");
      expect(registerPracticeResponse.status).toBe(StatusCodes.CREATED);
      expect(registerPracticeResponse.body).toHaveProperty("data");
      expect(registerPracticeResponse.body.data).toHaveProperty("praktikumId");
      const praktikumId = registerPracticeResponse.body.data.praktikumId;

      const jsonInput = {
        input: [
          {
            nama: "angka",
            tipe: "number",
          },
          {
            nama: "teks",
            tipe: "string",
          },
        ],
      };

      const jsonExpectedOutput = {
        output: [
          {
            nama: "hasilAngka",
            tipe: "number",
          },
          {
            nama: "hasilTeks",
            tipe: "string",
          },
        ],
      };

      const stringifiedInput = jsonInput;
      const stringifiedOutput = jsonExpectedOutput;
      const newSoal = {
        judulSoal: "Soal Variabel",
        praktikumId: praktikumId,
        deskripsiSoal: "Soal tentang variabel",
        input: stringifiedInput,
        expectedOutput: stringifiedOutput,
      };

      const registerSoalResponse = await request(host).post(SoalMgmtEndPoint).send(newSoal).set("Content-Type", "application/json");
      expect(registerSoalResponse.status).toBe(StatusCodes.CREATED);
      expect(registerSoalResponse.body).toHaveProperty("data");
      expect(registerSoalResponse.body.data).toHaveProperty("soalId");
      const soalId = registerSoalResponse.body.data.soalId;

      const getById = await request(host).get(`${SoalMgmtEndPoint}/${soalId}`);
      expect(getById.status).toBe(StatusCodes.OK);
      expect(getById.body).toHaveProperty("status");
      expect(getById.body.status).toBe("success");
      expect(getById.body).toHaveProperty("data");
      expect(getById.body.data).toHaveProperty("praktikumId");
      expect(getById.body.data.praktikumId).toBe(praktikumId);
      expect(getById.body.data).toHaveProperty("judulSoal");
      expect(getById.body.data).toHaveProperty("deskripsiSoal");
      expect(getById.body.data).toHaveProperty("input");
      expect(getById.body.data).toHaveProperty("expectedOutput");
      const parsedInput = getById.body.data.input;
      const parsedExpectedOutput = getById.body.data.expectedOutput;
      expect(parsedInput).toEqual(jsonInput);
      expect(parsedExpectedOutput).toEqual(jsonExpectedOutput);
    });
  });

  describe("UpdateInput", () => {
    it("Should response with status bad request when body is null", async () => {
      const response = await request(host).put(`${SoalMgmtEndPoint}/`).send({}).set("Content-Type", "application/json");
      expect(response.status).toBe(StatusCodes.BAD_REQUEST);
    });

    it("Should response with status not found when soalId is not found", async () => {
      const updatedInput = {
        soalId: "99999",
        input: {
          input: [
            {
              nama: "angka",
              tipe: "number",
            },
            {
              nama: "teks",
              tipe: "string",
            },
          ],
        },
        ExpectedOutput: {
          output: [
            { nama: "hasilAngka", tipe: "number" },
            { nama: "hasilTeks", tipe: "string" },
          ],
        },
      };
      const response = await request(host).put(`${SoalMgmtEndPoint}/`).send(updatedInput).set("Content-Type", "application/json");
      expect(response.status).toBe(StatusCodes.NOT_FOUND);
    });

    it("Should response with bad request when input and expectedOutput are not provided", async () => {
      const newPractice = {
        judul_praktikum: "Praktikum Basis Data",
        deskripsi: "Praktikum tentang basis data",
        tanggal_praktikum: "2023-10-01",
      };

      const practiceResponse = await request(host).post("/praktikum/").send(newPractice).set("Content-Type", "application/json");
      expect(practiceResponse.status).toBe(StatusCodes.CREATED);
      expect(practiceResponse.body).toHaveProperty("data");
      expect(practiceResponse.body.data).toHaveProperty("praktikumId");
      const praktikumId = practiceResponse.body.data.praktikumId;

      const jsonInput = {
        input: [
          {
            nama: "angka",
            tipe: "number",
          },
          {
            nama: "teks",
            tipe: "string",
          },
        ],
      };

      const expectedOutput = {
        output: [
          {
            nama: "hasilAngka",
            tipe: "number",
          },
          {
            nama: "hasilTeks",
            tipe: "string",
          },
        ],
      };

      const newSoal = {
        judulSoal: "Soal Algoritma",
        praktikumId: praktikumId,
        deskripsiSoal: "Soal tentang algoritma",
        input: jsonInput,
        expectedOutput: expectedOutput,
      };

      const registerSoalResponse = await request(host).post(SoalMgmtEndPoint).send(newSoal).set("Content-Type", "application/json");
      expect(registerSoalResponse.status).toBe(StatusCodes.CREATED);
      expect(registerSoalResponse.body).toHaveProperty("data");
      expect(registerSoalResponse.body.data).toHaveProperty("soalId");
      const soalId = registerSoalResponse.body.data.soalId;

      const updatedInput = {
        soalId: soalId,
      };

      const response = await request(host).put(`${SoalMgmtEndPoint}/`).send(updatedInput).set("Content-Type", "application/json");
      expect(response.status).toBe(StatusCodes.BAD_REQUEST);
    });

    it("Should response with status ok when only input is updated", async () => {
      const newPractice = {
        judul_praktikum: "Praktikum Basis Data",
        deskripsi: "Praktikum tentang basis data",
        tanggal_praktikum: "2023-10-01",
      };

      const practiceResponse = await request(host).post("/praktikum/").send(newPractice).set("Content-Type", "application/json");
      expect(practiceResponse.status).toBe(StatusCodes.CREATED);
      expect(practiceResponse.body).toHaveProperty("data");
      expect(practiceResponse.body.data).toHaveProperty("praktikumId");
      const praktikumId = practiceResponse.body.data.praktikumId;

      const jsonInput = {
        input: [
          {
            nama: "angka",
            tipe: "number",
          },
          {
            nama: "teks",
            tipe: "string",
          },
        ],
      };

      const expectedOutput = {
        output: [
          {
            nama: "hasilAngka",
            tipe: "number",
          },
          {
            nama: "hasilTeks",
            tipe: "string",
          },
        ],
      };

      const newSoal = {
        judulSoal: "Soal Algoritma",
        praktikumId: praktikumId,
        deskripsiSoal: "Soal tentang algoritma",
        input: jsonInput,
        expectedOutput: expectedOutput,
      };

      const registerSoalResponse = await request(host).post(SoalMgmtEndPoint).send(newSoal).set("Content-Type", "application/json");
      expect(registerSoalResponse.status).toBe(StatusCodes.CREATED);
      expect(registerSoalResponse.body).toHaveProperty("data");
      expect(registerSoalResponse.body.data).toHaveProperty("soalId");
      const soalId = registerSoalResponse.body.data.soalId;

      const updatedInput = {
        soalId: soalId,
        input: {
          input: [
            {
              nama: "angkaUpdated",
              tipe: "number",
            },
            {
              nama: "teksUpdated",
              tipe: "string",
            },
          ],
        },
      };

      const response = await request(host).put(`${SoalMgmtEndPoint}/`).send(updatedInput).set("Content-Type", "application/json");
      expect(response.status).toBe(StatusCodes.OK);
      expect(response.body).toHaveProperty("status");
      expect(response.body.status).toBe("success");
      expect(response.body).toHaveProperty("data");
      expect(response.body.data).toHaveProperty("soalId");
      expect(response.body.data.soalId).toBe(soalId);

      const getById = await request(host).get(`${SoalMgmtEndPoint}/${soalId}`);
      expect(getById.status).toBe(StatusCodes.OK);
      expect(getById.body).toHaveProperty("status");
      expect(getById.body.status).toBe("success");
      expect(getById.body).toHaveProperty("data");
      expect(getById.body.data).toHaveProperty("praktikumId");
      expect(getById.body.data.praktikumId).toBe(praktikumId);
      expect(getById.body.data).toHaveProperty("judulSoal");
      expect(getById.body.data).toHaveProperty("deskripsiSoal");
      expect(getById.body.data).toHaveProperty("input");
      expect(getById.body.data).toHaveProperty("expectedOutput");
      const parsedInput = getById.body.data.input;
      const parsedExpectedOutput = getById.body.data.expectedOutput;
      expect(parsedInput).toEqual(updatedInput.input);
      expect(parsedExpectedOutput).toEqual(expectedOutput);
    });

    it("Should response with status ok when only expectedOutput is updated", async () => {
      const newPractice = {
        judul_praktikum: "Praktikum Basis Data",
        deskripsi: "Praktikum tentang basis data",
        tanggal_praktikum: "2023-10-01",
      };

      const practiceResponse = await request(host).post("/praktikum/").send(newPractice).set("Content-Type", "application/json");
      expect(practiceResponse.status).toBe(StatusCodes.CREATED);
      expect(practiceResponse.body).toHaveProperty("data");
      expect(practiceResponse.body.data).toHaveProperty("praktikumId");
      const praktikumId = practiceResponse.body.data.praktikumId;

      const jsonInput = {
        input: [
          {
            nama: "angka",
            tipe: "number",
          },
          {
            nama: "teks",
            tipe: "string",
          },
        ],
      };

      const expectedOutput = {
        output: [
          {
            nama: "hasilAngka",
            tipe: "number",
          },
          {
            nama: "hasilTeks",
            tipe: "string",
          },
        ],
      };

      const newSoal = {
        judulSoal: "Soal Algoritma",
        praktikumId: praktikumId,
        deskripsiSoal: "Soal tentang algoritma",
        input: jsonInput,
        expectedOutput: expectedOutput,
      };

      const registerSoalResponse = await request(host).post(SoalMgmtEndPoint).send(newSoal).set("Content-Type", "application/json");
      expect(registerSoalResponse.status).toBe(StatusCodes.CREATED);
      expect(registerSoalResponse.body).toHaveProperty("data");
      expect(registerSoalResponse.body.data).toHaveProperty("soalId");
      const soalId = registerSoalResponse.body.data.soalId;

      const updatedInput = {
        soalId: soalId,
        ExpectedOutput: {
          output: [
            { nama: "hasilAngkaUpdated", tipe: "number" },
            { nama: "hasilTeksUpdated", tipe: "string" },
          ],
        },
      };

      const response = await request(host).put(`${SoalMgmtEndPoint}/`).send(updatedInput).set("Content-Type", "application/json");
      expect(response.status).toBe(StatusCodes.OK);
      expect(response.body).toHaveProperty("status");
      expect(response.body.status).toBe("success");
      expect(response.body).toHaveProperty("data");
      expect(response.body.data).toHaveProperty("soalId");
      expect(response.body.data.soalId).toBe(soalId);

      const getById = await request(host).get(`${SoalMgmtEndPoint}/${soalId}`);
      expect(getById.status).toBe(StatusCodes.OK);
      expect(getById.body).toHaveProperty("status");
      expect(getById.body.status).toBe("success");
      expect(getById.body).toHaveProperty("data");
      expect(getById.body.data).toHaveProperty("praktikumId");
      expect(getById.body.data.praktikumId).toBe(praktikumId);
      expect(getById.body.data).toHaveProperty("judulSoal");
      expect(getById.body.data).toHaveProperty("deskripsiSoal");
      expect(getById.body.data).toHaveProperty("input");
      expect(getById.body.data).toHaveProperty("expectedOutput");
      const parsedInput = getById.body.data.input;
      const parsedExpectedOutput = getById.body.data.expectedOutput;
      expect(parsedInput).toEqual(jsonInput);
      expect(parsedExpectedOutput).toEqual(updatedInput.ExpectedOutput);
    });
  });
});

describe("Scoring", () => {
  const ScoringEndPoint: string = "/nilai";

  const login = async (nim: string, password: string): Promise<string> => {
    const response = await request(host).post("/mahasiswa/login").send({ nim, password }).set("Content-Type", "application/json");
    return response.body.data.token;
  };

  const register = async (): Promise<NewMhs> => {
    const newMhs = {
      nama: "Mahasiswa Scoring test",
      nim: `2211014210${Math.floor(1000 + Math.random() * 9000)}`,
      password: "password123",
    };
    const _ = await request(host).post("/mahasiswa").send(newMhs).set("Content-Type", "application/json");
    return newMhs;
  };

  const registerSoal = async (praktikumId: string): Promise<Soal & { soalId: string }> => {
    const newSoal = {
      judulSoal: "Soal Scoring test",
      praktikumId: praktikumId,
      deskripsiSoal: "Soal tentang scoring",
      input: {
        input: [
          { nama: "angka", tipe: "number" },
          { nama: "teks", tipe: "string" },
        ],
      },
      expectedOutput: {
        output: [
          { nama: "hasilAngka", tipe: "number" },
          { nama: "hasilTeks", tipe: "string" },
        ],
      },
    };
    const response = await request(host).post("/soal").send(newSoal).set("Content-Type", "application/json");
    expect(response.status).toBe(StatusCodes.CREATED);
    expect(response.body).toHaveProperty("data");
    expect(response.body.data).toHaveProperty("soalId");
    return { ...newSoal, soalId: response.body.data.soalId };
  };

  const generateValidateAnswerPayload = (soalId: string): ValidateAnswerHandlerPayload => {
    const prob = Math.random();
    const answer = prob > 0.5 ? true : false;

    return {
      soalId: soalId,
      answer: answer,
    };
  };

  const registerPraktikum = async (): Promise<Praktikum & { praktikumId: string }> => {
    const newPractice = {
      judul_praktikum: "Praktikum Scoring test",
      deskripsi: "Praktikum tentang scoring",
      tanggal_praktikum: "2023-10-01",
    };
    const response = await request(host).post("/praktikum/").send(newPractice).set("Content-Type", "application/json");
    expect(response.status).toBe(StatusCodes.CREATED);
    expect(response.body).toHaveProperty("data");
    expect(response.body.data).toHaveProperty("praktikumId");
    return { ...newPractice, praktikumId: response.body.data.praktikumId };
  };

  describe("validateAnswer", () => {
    it("Should response with unauthorized if no token is provided", async () => {
      const response = await request(host).post(`${ScoringEndPoint}`).send({}).set("Content-Type", "application/json");
      expect(response.status).toBe(StatusCodes.UNAUTHORIZED);
      expect(response.body).toHaveProperty("status");
      expect(response.body).toHaveProperty("message");
      expect(response.body.status).toBe("error");
      expect(response.body.message).toBeDefined();
    });

    it("Should response with unauthorized if invalid token is provided", async () => {
      const response = await request(host).post(`${ScoringEndPoint}`).set("Authorization", "Bearer invalid_token").send({}).set("Content-Type", "application/json");
      expect(response.status).toBe(StatusCodes.UNAUTHORIZED);
      expect(response.body).toHaveProperty("status");
      expect(response.body).toHaveProperty("message");
      expect(response.body.status).toBe("error");
      expect(response.body.message).toBeDefined();
    });

    it("Should response with bad request if body is not valid", async () => {
      const newMhs = await register();
      const token = await login(newMhs.nim, newMhs.password);
      const response = await request(host).post(`${ScoringEndPoint}`).set("Authorization", `Bearer ${token}`).send({}).set("Content-Type", "application/json");
      expect(response.status).toBe(StatusCodes.BAD_REQUEST);
      expect(response.body).toHaveProperty("status");
      expect(response.body).toHaveProperty("message");
      expect(response.body.status).toBe("error");
      expect(response.body.message).toBeDefined();
    });

    it("Should response with not found if soalId is not found", async () => {
      const newMhs = await register();
      const token = await login(newMhs.nim, newMhs.password);
      const answerPayload = {
        soalId: "99999",
        answer: false,
      };
      const response = await request(host).post(`${ScoringEndPoint}`).set("Authorization", `Bearer ${token}`).send(answerPayload).set("Content-Type", "application/json");
      expect(response.status).toBe(StatusCodes.NOT_FOUND);
      expect(response.body).toHaveProperty("status");
      expect(response.body).toHaveProperty("message");
      expect(response.body.status).toBe("error");
      expect(response.body.message).toBeDefined();
    });
  });

  describe("GetNilaiByPraktikumId", () => {
    it("Should response with unauthorized if no token is provided", async () => {
      const response = await request(host).get(`${ScoringEndPoint}/99999`);
      expect(response.status).toBe(StatusCodes.UNAUTHORIZED);
      expect(response.body).toHaveProperty("status");
      expect(response.body).toHaveProperty("message");
      expect(response.body.status).toBe("error");
      expect(response.body.message).toBeDefined();
    });

    it("Should response with unauthorized if invalid token is provided", async () => {
      const response = await request(host).get(`${ScoringEndPoint}/99999`).set("Authorization", "Bearer invalid_token");
      expect(response.status).toBe(StatusCodes.UNAUTHORIZED);
      expect(response.body).toHaveProperty("status");
      expect(response.body).toHaveProperty("message");
      expect(response.body.status).toBe("error");
      expect(response.body.message).toBeDefined();
    });

    it("Should response with not found if praktikumId is not found", async () => {
      const newMhs = await register();
      const token = await login(newMhs.nim, newMhs.password);
      const response = await request(host).get(`${ScoringEndPoint}/99999`).set("Authorization", `Bearer ${token}`);
      expect(response.status).toBe(StatusCodes.NOT_FOUND);
      expect(response.body).toHaveProperty("status");
      expect(response.body).toHaveProperty("message");
      expect(response.body.status).toBe("error");
      expect(response.body.message).toBeDefined();
    });
    it("Should response with ok if praktikumId is found", async () => {
      const newMhs = await register();
      const token = await login(newMhs.nim, newMhs.password);
      const newPraktikum = await registerPraktikum();
      const soalIds: string[] = [];
      for (let i = 0; i < 4; i++) {
        const soalId = await registerSoal(newPraktikum.praktikumId);
        soalIds.push(soalId.soalId);
      }
      for (const soalId of soalIds) {
        const answerPayload = generateValidateAnswerPayload(soalId);
        const response = await request(host).post(`${ScoringEndPoint}`).set("Authorization", `Bearer ${token}`).send(answerPayload).set("Content-Type", "application/json");
        expect(response.status).toBe(StatusCodes.OK);
      }
      const getNilaiResponse = await request(host).get(`${ScoringEndPoint}/${newPraktikum.praktikumId}`).set("Authorization", `Bearer ${token}`);
      expect(getNilaiResponse.status).toBe(StatusCodes.OK);
      expect(getNilaiResponse.body).toHaveProperty("status");
      expect(getNilaiResponse.body.status).toBe("success");
      expect(getNilaiResponse.body).toHaveProperty("data");
      expect(getNilaiResponse.body.data).toHaveProperty("praktikum_id");
      expect(getNilaiResponse.body.data.praktikum_id).toBe(newPraktikum.praktikumId);
      expect(getNilaiResponse.body.data.hasil).toBeArrayOfSize(soalIds.length);
    });
  });
});
