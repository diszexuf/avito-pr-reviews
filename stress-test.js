import http from 'k6/http';
import { check, sleep, group } from 'k6';

// Нагрузочное тестирование:
// - 5 RPS
// - 99.9% успешных запросов
// - 99.9% запросов должны отвечать до 300ms
export const options = {
    stages: [
        { duration: '30s', target: 5 },
        { duration: '5m', target: 5 },
    ],

    thresholds: {
        http_req_failed: ['rate<0.001'],
        http_req_duration: ['p(99.9)<300', 'avg<100', 'p(95)<200', 'p(99)<250'],
    },
};

const BASE_URL = 'http://localhost:8080';

function randomTeamID() {
    return `team-${Math.floor(Math.random() * 20) + 1}`;
}

function randomUserID() {
    return `user-${Math.floor(Math.random() * 200) + 1}`;
}

export default function () {
    group('Get Team', () => {
        const teamName = randomTeamID();
        const res = http.get(`${BASE_URL}/team/get?team_name=${teamName}`);
        check(res, { 'get team status is 200': (r) => r.status === 200 });
    });

    sleep(0.2);

    group('Set User Active', () => {
        const userID = randomUserID();
        const payload = JSON.stringify({
            user_id: userID,
            is_active: Math.random() > 0.5,
        });
        const headers = { 'Content-Type': 'application/json' };

        const res = http.post(`${BASE_URL}/users/setIsActive`, payload, { headers });
        check(res, { 'set active status is 200': (r) => r.status === 200 });
    });

    sleep(0.2);

    group('Get PRs by Reviewer', () => {
        const userID = randomUserID();
        const res = http.get(`${BASE_URL}/users/getReview?user_id=${userID}`);
        check(res, { 'get PRs status is 200': (r) => r.status === 200 });
    });

    sleep(0.2);

    group('Create PR', () => {
        const payload = JSON.stringify({
            pull_request_id: `pr-${Math.floor(Math.random() * 1000000)}`,
            pull_request_name: 'Load test PR',
            author_id: randomUserID(),  // используем реального юзера
        });
        const headers = { 'Content-Type': 'application/json' };

        const res = http.post(`${BASE_URL}/pullRequest/create`, payload, { headers });
        check(res, {
            'create PR status is 201 or 409': (r) => r.status === 201 || r.status === 409,
        });
    });

    sleep(0.2);
}