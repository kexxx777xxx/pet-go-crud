import http from 'k6/http';
import {check} from 'k6';
import {randomIntBetween, randomString} from 'https://jslib.k6.io/k6-utils/1.4.0/index.js';

const HOST = 'http://app:8080'
export const options = {
    vus: 2000,           // 20 віртуальних юзерів одночасно
    duration: '10s',   // ганяємо 10 секунд
};

export default function () {
    const name = `${randomString(randomIntBetween(5, 10))} ${randomString(randomIntBetween(5, 10))}`;
    const email = `${randomString(randomIntBetween(5, 10))}@${randomString(randomIntBetween(5, 10))}.${randomString(randomIntBetween(2, 4))}`;

    const payload = JSON.stringify({
        name: name,
        email: email,
    });

    const params = {
        headers: {'Content-Type': 'application/json'},
    };

    const res = http.post(`${HOST}/users`, payload, params);

    check(res, {
        'status is 201': (r) => r.status === 201,
    });
}