insert into teams (team_name)
select 'team-' || g
from generate_series(1, 20) as g;

insert into users (user_id, username, team_name, is_active)
select 'user-' || g,
       'username-' || g,
       'team-' || (g % 20 + 1),
       case when random() > 0.1 then true else false end
from generate_series(1, 200) as g;
