import http from 'k6/http';
import { check, sleep, group } from 'k6';

export const options = {
    stages: [
        { duration: '1m', target: 10 },
        { duration: '1m', target: 20 },
        { duration: '1m', target: 30 },
        { duration: '2m', target: 30 },
    ],

    vus: 50,
    thresholds: {
        http_req_failed: ['rate<0.01'],
        http_req_duration: ['p(95)<300'],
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

    sleep(0.5);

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

    sleep(0.5);

    group('Get PRs by Reviewer', () => {
        const userID = randomUserID();
        const res = http.get(`${BASE_URL}/users/getReview?user_id=${userID}`);
        check(res, { 'get PRs status is 200': (r) => r.status === 200 });
    });

    sleep(0.5);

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

    sleep(0.5);

    group('Reassign Reviewer', () => {
        const payload = JSON.stringify({
            pull_request_id: `pr-${Math.floor(Math.random() * 1000000)}`,
            old_user_id: randomUserID(),
        });
        const headers = { 'Content-Type': 'application/json' };

        const res = http.post(`${BASE_URL}/pullRequest/reassign`, payload, { headers });
        check(res, {
            'reassign status is 200, 404 or 409': (r) => [200, 404, 409].includes(r.status),
        });
    });

    sleep(0.5);

    group('Merge PR', () => {
        const payload = JSON.stringify({
            pull_request_id: `pr-${Math.floor(Math.random() * 1000000)}`,  // случайный PR
        });
        const headers = { 'Content-Type': 'application/json' };

        const res = http.post(`${BASE_URL}/pullRequest/merge`, payload, { headers });
        check(res, {
            'merge status is 200 or 404': (r) => r.status === 200 || r.status === 404,
        });
    });

    sleep(0.5);
}